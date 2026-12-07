-- +goose Up
CREATE TABLE alert_rules (
    id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id        uuid NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    endpoint_id       uuid REFERENCES webhook_endpoints (id) ON DELETE CASCADE, -- NULL = whole project
    name              text NOT NULL,
    enabled           boolean NOT NULL DEFAULT true,
    -- event: any request; status_class: responses in a class (4 = 4xx, 5 = 5xx);
    -- silence: no request for silence_minutes.
    trigger           text NOT NULL CHECK (trigger IN ('event', 'status_class', 'silence')),
    status_class      integer CHECK (status_class IN (4, 5)),
    silence_minutes   integer CHECK (silence_minutes BETWEEN 1 AND 10080),
    channel           text NOT NULL CHECK (channel IN ('slack', 'discord', 'webhook', 'email')),
    target            text NOT NULL,
    cooldown_minutes  integer NOT NULL DEFAULT 5 CHECK (cooldown_minutes BETWEEN 0 AND 1440),
    -- Evaluation state, owned by the worker.
    checked_until     timestamptz NOT NULL DEFAULT now(),
    silence_notified  boolean NOT NULL DEFAULT false,
    last_triggered_at timestamptz,
    last_error        text,
    created_at        timestamptz NOT NULL DEFAULT now(),
    updated_at        timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT alert_trigger_params CHECK (
        (trigger = 'status_class' AND status_class IS NOT NULL) OR
        (trigger = 'silence' AND silence_minutes IS NOT NULL) OR
        trigger = 'event'
    )
);
CREATE INDEX alert_rules_project_idx ON alert_rules (project_id, created_at);
CREATE INDEX alert_rules_enabled_idx ON alert_rules (enabled) WHERE enabled;
CREATE TRIGGER alert_rules_set_updated_at BEFORE UPDATE ON alert_rules
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE alert_deliveries (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    alert_id   uuid NOT NULL REFERENCES alert_rules (id) ON DELETE CASCADE,
    success    boolean NOT NULL,
    message    text NOT NULL,
    error      text,
    is_test    boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX alert_deliveries_alert_idx ON alert_deliveries (alert_id, created_at DESC);

-- +goose Down
DROP TABLE alert_deliveries;
DROP TABLE alert_rules;
