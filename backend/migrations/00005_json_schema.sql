-- +goose Up
-- Optional JSON Schema each request body is validated against.
ALTER TABLE webhook_endpoints ADD COLUMN json_schema jsonb;

ALTER TABLE webhook_events
    ADD COLUMN schema_valid boolean,   -- NULL when the endpoint has no schema
    ADD COLUMN schema_errors jsonb;
CREATE INDEX webhook_events_schema_invalid_idx ON webhook_events (project_id, received_at DESC)
    WHERE schema_valid = false;

-- +goose Down
DROP INDEX webhook_events_schema_invalid_idx;
ALTER TABLE webhook_events DROP COLUMN schema_errors, DROP COLUMN schema_valid;
ALTER TABLE webhook_endpoints DROP COLUMN json_schema;
