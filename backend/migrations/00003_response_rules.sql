-- +goose Up
-- Ordered conditional responses per endpoint. The first matching enabled rule
-- decides the response; otherwise the endpoint's default response is used.
CREATE TABLE endpoint_rules (
    id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    endpoint_id       uuid NOT NULL REFERENCES webhook_endpoints (id) ON DELETE CASCADE,
    position          integer NOT NULL,
    name              text NOT NULL,
    enabled           boolean NOT NULL DEFAULT true,
    match_mode        text NOT NULL DEFAULT 'all' CHECK (match_mode IN ('all', 'any')),
    conditions        jsonb NOT NULL DEFAULT '[]'::jsonb,
    every_nth         integer CHECK (every_nth BETWEEN 2 AND 1000),
    probability       integer CHECK (probability BETWEEN 1 AND 99),
    response_status   integer NOT NULL CHECK (response_status BETWEEN 100 AND 599),
    response_headers  jsonb NOT NULL DEFAULT '{}'::jsonb,
    response_body     text NOT NULL DEFAULT '',
    response_delay_ms integer NOT NULL DEFAULT 0 CHECK (response_delay_ms BETWEEN 0 AND 30000),
    created_at        timestamptz NOT NULL DEFAULT now(),
    updated_at        timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX endpoint_rules_endpoint_idx ON endpoint_rules (endpoint_id, position);
CREATE TRIGGER endpoint_rules_set_updated_at BEFORE UPDATE ON endpoint_rules
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Counts requests per endpoint for "every Nth request" rules.
ALTER TABLE webhook_endpoints ADD COLUMN request_count bigint NOT NULL DEFAULT 0;

-- Which rule produced the response (the name is kept if the rule is deleted).
ALTER TABLE webhook_events
    ADD COLUMN matched_rule_id uuid,
    ADD COLUMN matched_rule_name text;

-- +goose Down
ALTER TABLE webhook_events DROP COLUMN matched_rule_name, DROP COLUMN matched_rule_id;
ALTER TABLE webhook_endpoints DROP COLUMN request_count;
DROP TABLE endpoint_rules;
