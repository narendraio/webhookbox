-- +goose Up
CREATE TABLE webhook_endpoints (
    id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id        uuid NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    name              text NOT NULL,
    token             text NOT NULL,
    enabled           boolean NOT NULL DEFAULT true,
    -- Simulated response returned to the sender.
    response_status   integer NOT NULL DEFAULT 200 CHECK (response_status BETWEEN 100 AND 599),
    response_headers  jsonb NOT NULL DEFAULT '{}'::jsonb,
    response_body     text NOT NULL DEFAULT '',
    response_delay_ms integer NOT NULL DEFAULT 0 CHECK (response_delay_ms BETWEEN 0 AND 30000),
    -- Optional signature verification: 'stripe', 'github' or 'hmac_sha256'.
    signature_scheme  text CHECK (signature_scheme IN ('stripe', 'github', 'hmac_sha256')),
    signing_secret    text,
    created_at        timestamptz NOT NULL DEFAULT now(),
    updated_at        timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX webhook_endpoints_token_key ON webhook_endpoints (token);
CREATE INDEX webhook_endpoints_project_id_idx ON webhook_endpoints (project_id, created_at DESC);
CREATE TRIGGER webhook_endpoints_set_updated_at BEFORE UPDATE ON webhook_endpoints
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Captured requests. Rows are immutable once written.
CREATE TABLE webhook_events (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    endpoint_id     uuid NOT NULL REFERENCES webhook_endpoints (id) ON DELETE CASCADE,
    project_id      uuid NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    method          text NOT NULL,
    path            text NOT NULL DEFAULT '/',
    query           jsonb NOT NULL DEFAULT '{}'::jsonb,
    headers         jsonb NOT NULL DEFAULT '{}'::jsonb,
    body            bytea NOT NULL DEFAULT ''::bytea,
    body_size       integer NOT NULL DEFAULT 0,
    content_type    text NOT NULL DEFAULT '',
    source_ip       text NOT NULL DEFAULT '',
    response_status integer NOT NULL,
    duration_us     bigint NOT NULL DEFAULT 0,
    signature_valid boolean,
    received_at     timestamptz NOT NULL DEFAULT now(),
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX webhook_events_endpoint_received_idx ON webhook_events (endpoint_id, received_at DESC, id DESC);
CREATE INDEX webhook_events_project_received_idx ON webhook_events (project_id, received_at DESC, id DESC);
CREATE INDEX webhook_events_project_method_idx ON webhook_events (project_id, method);
CREATE INDEX webhook_events_project_status_idx ON webhook_events (project_id, response_status);
CREATE INDEX webhook_events_received_at_idx ON webhook_events (received_at);

CREATE TABLE webhook_replays (
    id                    uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id              uuid REFERENCES webhook_events (id) ON DELETE SET NULL,
    endpoint_id           uuid REFERENCES webhook_endpoints (id) ON DELETE SET NULL,
    project_id            uuid NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    created_by            uuid REFERENCES users (id) ON DELETE SET NULL,
    target_url            text NOT NULL,
    method                text NOT NULL,
    headers               jsonb NOT NULL DEFAULT '{}'::jsonb,
    body                  bytea NOT NULL DEFAULT ''::bytea,
    max_attempts          integer NOT NULL DEFAULT 1 CHECK (max_attempts BETWEEN 1 AND 10),
    retry_interval_ms     integer NOT NULL DEFAULT 5000 CHECK (retry_interval_ms BETWEEN 0 AND 3600000),
    attempts              integer NOT NULL DEFAULT 0,
    status                text NOT NULL DEFAULT 'pending'
                          CHECK (status IN ('pending', 'running', 'succeeded', 'failed', 'cancelled')),
    next_attempt_at       timestamptz NOT NULL DEFAULT now(),
    locked_until          timestamptz,
    last_response_status  integer,
    last_response_headers jsonb,
    last_response_body    bytea,
    last_error            text,
    last_duration_ms      integer,
    attempt_log           jsonb NOT NULL DEFAULT '[]'::jsonb,
    completed_at          timestamptz,
    created_at            timestamptz NOT NULL DEFAULT now(),
    updated_at            timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX webhook_replays_project_idx ON webhook_replays (project_id, created_at DESC);
CREATE INDEX webhook_replays_event_idx ON webhook_replays (event_id);
CREATE INDEX webhook_replays_due_idx ON webhook_replays (next_attempt_at)
    WHERE status IN ('pending', 'running');
CREATE TRIGGER webhook_replays_set_updated_at BEFORE UPDATE ON webhook_replays
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- +goose Down
DROP TABLE webhook_replays;
DROP TABLE webhook_events;
DROP TABLE webhook_endpoints;
