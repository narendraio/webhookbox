# WebhookBox

Self-hosted, open-source webhook testing and debugging. Generate unique webhook URLs,
capture and inspect incoming requests in real time, replay them with retries, and
simulate failures and signed provider events.

> **Status:** under active development. Phase 1 (foundation, database, authentication)
> is complete. See [tasks.md](tasks.md) for the build plan and progress.

## Quick start

Requirements: Docker with Compose v2.

```bash
cp .env.example .env
# Set POSTGRES_PASSWORD and JWT_SECRET (e.g. `openssl rand -base64 48`)
docker compose up -d
```

Open http://localhost:3000 and create an account.

| Service   | Default URL            | Purpose                              |
|-----------|------------------------|--------------------------------------|
| dashboard | http://localhost:3000  | Web UI                               |
| api       | http://localhost:8080  | REST API (`/api/v1`)                 |
| ingest    | http://localhost:8081  | Receives webhooks (`/h/<token>`)     |
| worker    | —                      | Replays, retries, retention          |

Ports can be changed with `DASHBOARD_PORT`, `API_PORT` and `INGEST_PORT` in `.env`.

## Architecture

Four services (dashboard, API, ingestion, worker) on PostgreSQL and Redis. Events are
persisted before the sender gets a response; Redis is used for real-time fan-out and as
a wake-up signal only, never as the source of truth. Details:
[docs/architecture.md](docs/architecture.md).

```
backend/            Go module (Gin, pgx, go-redis)
  cmd/api           REST API + WebSockets
  cmd/ingest        Webhook receiver
  cmd/worker        Replay/retry and retention jobs
  cmd/migrate       Applies migrations and exits
  internal/         Shared packages (auth, store, config, httpx, …)
  migrations/       SQL migrations (embedded into the binaries)
dashboard/          Next.js App Router + HeroUI + Tailwind + Zustand
docs/               Architecture notes
```

## Development

Prerequisites: Go 1.26+, Node.js 22+, PostgreSQL 17, Redis 7.

```bash
# Backend (migrations run automatically on API start)
cd backend
export DATABASE_URL=postgres://localhost:5432/webhookbox?sslmode=disable
export JWT_SECRET=$(openssl rand -base64 48)
go run ./cmd/api      # :8080
go run ./cmd/ingest   # :8081
go run ./cmd/worker

# Dashboard (proxies /api/* to API_INTERNAL_URL)
cd dashboard
npm install
API_INTERNAL_URL=http://localhost:8080 npm run dev   # :3000
```

### Tests

```bash
make test               # Go unit tests, go vet, eslint, tsc
createdb webhookbox_test
make test-integration   # adds API integration tests against Postgres
```

`make test-integration` drops and recreates the `public` schema of `TEST_DATABASE_URL`;
point it at a throwaway database.

## Forward webhooks to localhost

The `webhookbox` CLI streams captured webhooks to a local server, so you can work on
your handler without exposing your machine to the internet.

```bash
go install github.com/narendraio/webhookbox/backend/cmd/webhookbox@latest   # or: make cli

export WEBHOOKBOX_API_URL=http://localhost:3000   # dashboard URL (or the API URL)
export WEBHOOKBOX_API_KEY=wbk_...                 # Settings → API keys

webhookbox endpoints
webhookbox listen --endpoint "Stripe payments" --forward http://localhost:4000/webhooks
```

Each request is replayed with its method, headers, query string and body (add
`--preserve-path` to append the captured path). If the connection drops, the CLI
reconnects and forwards anything captured in the meantime.

## Teams and sharing

- **Members:** Settings → Members. Owners invite by email as *editor* (manage endpoints,
  rules, alerts, events) or *viewer* (read-only). Existing users are added at once; others
  get an invitation link (valid 7 days, only for the invited email). Owners manage
  members, API keys and project settings.
- **Share a request:** the **Share** button in the inspector creates a read-only public
  link (1 hour to 30 days). Authorization, cookie, token and signature headers are hidden
  by default, and the sender IP is never shown. Links can be revoked at any time.

## API authentication

- **Dashboard sessions:** `POST /api/v1/auth/login` sets an HttpOnly `wb_session` cookie.
- **API keys:** create one under Settings → API keys, then send
  `Authorization: Bearer wbk_…`. Keys are scoped to one project.

## License

MIT
