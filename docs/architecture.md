# WebhookBox Architecture

WebhookBox is a self-hosted webhook testing and debugging platform. This document
describes how the pieces fit together and the reasoning behind the main decisions.

## Services

```
                         ┌───────────────────────────┐
  Browser ──────────────▶│ dashboard (Next.js :3000) │
     │                   │  /api/* rewritten to API  │
     │                   └─────────────┬─────────────┘
     │ WebSocket (ticket auth)         │ HTTP (same-origin cookie)
     ▼                                 ▼
  ┌──────────────────────────────────────────┐      ┌──────────────┐
  │ api (Go/Gin :8080)                       │◀────▶│  PostgreSQL  │
  │  REST, auth, WS hub, replay enqueue      │      └──────▲───────┘
  └──────────────┬───────────────────────────┘             │
                 │ subscribe events / enqueue replays      │
                 ▼                                         │
            ┌─────────┐                                    │
            │  Redis  │◀──────── publish event.created ────┤
            └────┬────┘                                    │
                 │ replay jobs                             │
                 ▼                                         │
  ┌──────────────────────────────┐   ┌──────────────────────┴─────┐
  │ worker (Go)                  │   │ ingest (Go/Gin :8081)       │
  │  replays, retries, retention │   │  ANY /h/:token/*path        │
  └──────────────────────────────┘   └─────────────────────────────┘
                                          ▲
  Third-party senders (Stripe, GitHub…) ──┘
```

| Service     | Responsibility | Scales by |
|-------------|----------------|-----------|
| `dashboard` | UI. Server-side rewrites proxy `/api/*` to the API so auth cookies stay same-origin. | Stateless, horizontal |
| `api`       | REST API, auth, project/endpoint/event/replay management, WebSocket fan-out, OpenAPI docs. | Stateless, horizontal (each instance subscribes to Redis) |
| `ingest`    | Receives webhooks on unguessable URLs, persists them, responds with the endpoint's configured response. Nothing else. | Stateless, horizontal |
| `worker`    | Executes replays with retries, enforces retention. | Horizontal (Postgres row locking) |
| `postgres`  | Source of truth for everything. | — |
| `redis`     | Pub/sub for real-time updates, low-latency replay job signal, rate limit counters. | — |

All Go services live in one Go module (`backend/`) with one binary per service under
`backend/cmd/*`. They share the domain packages in `backend/internal/*` and are
deployed and scaled independently. One module keeps shared code (models, config,
logging) in one place without publishing internal libraries.

## Reliability rules

1. **Persist before acknowledge.** `ingest` writes the event to Postgres in the request
   path and only then returns the configured response. If the insert fails the sender
   gets `503` so it retries.
2. **Redis is never the source of truth.** After the insert, `ingest` publishes
   `event.created` to Redis on a best-effort basis. If Redis is down, the event is still
   stored; the dashboard catches up when it reconnects or refetches.
3. **Replays are an outbox.** The API inserts a `webhook_replays` row (`pending`) and
   then pushes the id to a Redis list as a wake-up signal. The worker claims jobs with
   `SELECT … FOR UPDATE SKIP LOCKED` on `next_attempt_at <= now()` and also polls
   Postgres every few seconds, so jobs run even if the Redis push was lost.
4. **Original events are immutable.** Replays copy method/headers/body into the replay
   row; edits apply only to that copy.

## Security

- **Endpoint URLs**: 32 random bytes from `crypto/rand`, base62-encoded (≈190 bits).
- **Auth (dashboard)**: email + bcrypt password. The API issues an HS256 JWT in an
  `HttpOnly`, `SameSite=Lax` cookie. Every mutating request also requires same-origin
  (cookie is `SameSite=Lax`; API checks `Origin` against `DASHBOARD_ORIGIN`).
- **Auth (programmatic)**: project-scoped API keys `wbk_<random>`; only a SHA-256 hash
  is stored. Sent as `Authorization: Bearer wbk_…`.
- **Authorization**: every resource belongs to a project; every query filters by
  projects owned by the caller (or the API key's project).
- **WebSocket**: the browser fetches a short-lived (60s) ticket from the API, then
  connects to `/api/v1/ws?ticket=…`. Origin is checked.
- **SSRF**: replay targets go through a dialer that resolves the host and refuses
  loopback, private, link-local, multicast and unspecified addresses (checked at
  connect time, so DNS rebinding cannot bypass it). Only `http`/`https`. Redirects
  are not followed. `REPLAY_ALLOW_PRIVATE_NETWORKS=true` relaxes this for local dev.
- **Limits**: max request body (`INGEST_MAX_BODY_BYTES`), per-endpoint and per-IP rate
  limits in `ingest`, per-IP limits on auth routes in `api`.
- **Secrets**: only from environment variables; `.env.example` documents them.

## Data model

See `backend/migrations/`. Tables: `users`, `projects`, `project_settings`,
`api_keys`, `webhook_endpoints`, `webhook_events`, `webhook_replays`. UUID primary
keys (`gen_random_uuid()`), `created_at`/`updated_at` everywhere, foreign keys with
`ON DELETE CASCADE` from owned rows to their parent.

Event bodies are stored as `bytea` (binary-safe) with `body_size` and
`content_type`; the API returns bodies base64-encoded plus a UTF-8 preview when valid.

## Real-time flow

1. `ingest` stores the event, publishes `{project_id, endpoint_id, event_id}` to
   Redis channel `wb:events`.
2. Every `api` instance subscribes to `wb:events` and forwards it to WebSocket
   clients subscribed to that project (authorization checked when they subscribe).
3. The dashboard prepends the event summary to the live list (Zustand store).

Replay status changes travel the same way on `wb:replays`.

## Observability

- Structured JSON logs (`log/slog`) with request ids.
- `GET /healthz` (liveness) and `GET /readyz` (Postgres + Redis) on each HTTP service.

## Configuration

Everything is configured through environment variables; see `.env.example`.
