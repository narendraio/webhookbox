# WebhookBox — Implementation Checklist

Architecture: see [docs/architecture.md](docs/architecture.md).

Legend: `[x]` done · `[ ]` to do

## Phase 1 — Project setup, Docker, database, authentication

- [x] Architecture document
- [x] Monorepo layout: `backend/` (Go module, `cmd/{api,ingest,worker,migrate}`), `dashboard/` (Next.js)
- [x] Shared Go packages: config (env), structured logging (slog), Postgres pool (pgx), Redis client, graceful HTTP server
- [x] SQL migrations (embedded, run by `migrate` binary and on API start):
  - [x] `users`, `projects`, `project_settings`, `api_keys`
  - [x] `webhook_endpoints`, `webhook_events`, `webhook_replays`
  - [x] Indexes, foreign keys, `updated_at` trigger
- [x] Auth
  - [x] Register (creates default project + settings), login, logout, `GET /me`
  - [x] bcrypt passwords, HS256 JWT in HttpOnly cookie
  - [x] Project-scoped API keys (create, list, revoke; SHA-256 hashed)
  - [x] Auth middleware (cookie or API key), Origin check for cookie-auth mutations
  - [x] Per-IP rate limit on auth routes
- [x] Projects API: list, create, rename, settings (retention days)
- [x] Health endpoints `/healthz`, `/readyz` (+ `healthcheck` binary for distroless images)
- [x] Dockerfiles (multi-stage) for Go services and dashboard
- [x] `docker-compose.yml` with postgres, redis, migrate, api, ingest, worker, dashboard + healthchecks
- [x] `.env.example`
- [x] Dashboard: Next.js App Router + TS + Tailwind + HeroUI + Zustand
  - [x] Login / register pages
  - [x] App shell: sidebar (Overview, Endpoints, Event History, Replays, Settings), top bar (search, theme switcher, user menu)
  - [x] Dark (default) / light theme
  - [x] Settings page: API keys, project retention
- [x] Tests: password/JWT/API-key units; auth HTTP integration tests against Postgres

## Phase 2 — Endpoints and ingestion

- [x] Endpoints API: create, list, get, update (name, enabled, response config), delete
- [x] Secure token generation (32 bytes, base62)
- [x] Ingest service `ANY /h/:token` and `/h/:token/*path`
  - [x] Endpoint lookup with short in-memory cache; disabled → 410
  - [x] Body size limit (413), capture method, path, query, headers, body, content type, source IP, size, duration
  - [x] Persist before responding; DB failure → 503
  - [x] Configured response (status, headers, body, delay)
  - [x] Best-effort publish to Redis `wb:events`
  - [x] Rate limiting per endpoint and per IP (429)
- [x] Dashboard: endpoints list, create dialog, enable/disable, endpoint detail with URL + copy + cURL example
- [x] Tests: token generation, ingest handler (body limit, disabled, persistence), endpoint authz

## Phase 3 — Real-time inspector and event history

- [x] Events API: list with filters (endpoint, method, status, date range, text search), pagination, get, delete, clear
- [x] WebSocket hub in API (cookie or API-key auth, proxied through the dashboard origin), Redis subscription, project-scoped fan-out
- [x] Dashboard endpoint detail: live activity panel, request list, inspector tabs (Headers, Query, Body, Response)
- [x] Body viewer: JSON pretty print, XML, form-data / urlencoded table, text, binary (hex + download)
- [x] Event History page with filters + pagination
- [x] Overview page: stats (endpoints, events 24h, success rate, replays) + recent activity
- [x] Top-bar search → event history
- [x] Tests: event filters, cross-project isolation (WS covered by manual e2e)

## Phase 4 — Replay and retry

- [ ] Replays API: create from event (edit method/headers/body, target URL, max attempts, interval), list, get, cancel
- [ ] Outbox: insert row, push id to Redis list
- [ ] Worker: claim with `FOR UPDATE SKIP LOCKED`, BRPOP wake-up + DB polling fallback
- [ ] SSRF-safe HTTP client (dial-time IP checks, no redirects, timeouts, response size cap)
- [ ] Retry with fixed interval, attempt log, final status; publish `wb:replays`
- [ ] Dashboard: replay dialog from inspector, Replays page with live status + response details
- [ ] Tests: SSRF guard, worker state machine against Postgres

## Phase 5 — Simulation, signatures, integrations

- [ ] Endpoint response simulation: status, delay (timeout simulation), headers, body; presets
- [ ] Signature verification config per endpoint: Stripe (`Stripe-Signature`), GitHub (`X-Hub-Signature-256`), generic HMAC-SHA256
- [ ] Ingest records `signature_valid` on events; inspector shows result
- [ ] Sample event generator (Stripe `payment_intent.succeeded`, `checkout.session.completed`; GitHub `push`, `pull_request`; generic) sent through ingestion, signed with the endpoint secret
- [ ] Integration guides in the UI (Stripe CLI, GitHub webhook settings, cURL)
- [ ] Tests: signature verification for each scheme

## Phase 6 — Hardening, docs, deployment

- [ ] Retention job in worker (per-project `retention_days`)
- [ ] OpenAPI 3 spec (`backend/openapi.yaml`) served at `/api/docs` with Swagger UI
- [ ] Security headers, request ids, panic recovery
- [ ] Playwright e2e: register → create endpoint → send webhook → see it live → replay
- [ ] README: features, quick start, configuration, self-hosting, development, testing
- [ ] Production notes (TLS/reverse proxy, backups, scaling)
- [ ] `docker compose up -d` end-to-end verification

## Feature: Forward webhooks to localhost (CLI)

- [x] `webhookbox` CLI (`backend/cmd/webhookbox`): `listen`, `endpoints`
- [x] API-key auth over REST and WebSocket (direct API URL or dashboard URL)
- [x] Replays method, headers (minus hop-by-hop), query and body; optional `--preserve-path`
- [x] Reconnect with backoff and catch-up of events missed while disconnected; de-duplication
- [x] Module path matches the repository so `go install` works
- [x] Dashboard "Forward to localhost" snippet, README section, `make cli`

## Feature: Conditional response rules

- [x] `endpoint_rules` table (ordered), per-endpoint request counter, matched rule recorded on events
- [x] Conditions on method, path, header, query param, raw body and JSON field (dot path); match all/any
- [x] Operators: equals, not equals, contains, not contains, starts with, regex (RE2), exists, not exists
- [x] Triggers: every Nth request, percentage of requests
- [x] First matching enabled rule decides status, headers, body and delay; default response otherwise
- [x] `GET/PUT /endpoints/:id/rules` with validation and limits (20 rules, 10 conditions)
- [x] Rules tab editor; matched rule shown in request list and inspector
- [x] Tests: engine unit tests, ingest integration (JSON rule, fallback, every Nth), API validation and isolation

## Feature: Alerts and silence monitor

- [x] `alert_rules` + `alert_deliveries` tables (last 50 deliveries per alert)
- [x] Triggers: any request, 4xx/5xx responses, no requests for N minutes (+ "resumed" notice)
- [x] Scope: whole project or one endpoint; cooldown batches matching requests
- [x] Channels: Slack, Discord, generic JSON webhook, email (SMTP, optional)
- [x] Worker evaluates every `ALERT_INTERVAL`; row locks (`FOR NO KEY UPDATE SKIP LOCKED`) for multiple workers
- [x] SSRF-safe outbound client (`internal/netguard`): blocks private/loopback/metadata IPs at dial time, no redirects
- [x] API: CRUD, "send test", delivery history; Alerts page in the dashboard

## Feature: Payload validation and side-by-side diff

- [x] Optional JSON Schema per endpoint (`PUT /endpoints/:id/schema`); remote/file `$ref`s refused
- [x] Ingest validates bodies, stores `schema_valid` + up to 20 issues; invalid requests are still captured
- [x] Events filter `schema=invalid`; list badge; inspector Validation tab
- [x] Schema tab with editor and "Generate from latest request" (schema inference)
- [x] Compare dialog: diff two requests from the same endpoint (canonical JSON body line diff + headers)

## Feature: Teams and shareable event links

- [x] `project_members` (owner / editor / viewer), backfilled from existing owners
- [x] Role checks on every project route; API keys act as editors; WebSocket access by membership
- [x] Invite by email: existing users added directly, others via a 7-day link bound to their email
- [x] Change roles, remove members, leave a project; a project always keeps an owner
- [x] `event_shares`: hashed tokens, expiry, revoke; public `GET /api/v1/shared/:token` (rate limited)
- [x] Sensitive headers redacted by default; source IP never exposed
- [x] Dashboard: Members section, invite accept page, Share dialog, public `/share/:token` page, read-only UI for viewers
