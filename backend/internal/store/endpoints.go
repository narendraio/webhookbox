package store

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Endpoint is a webhook receiving URL and the response it simulates.
type Endpoint struct {
	ID              uuid.UUID         `json:"id"`
	ProjectID       uuid.UUID         `json:"project_id"`
	Name            string            `json:"name"`
	Token           string            `json:"token"`
	Enabled         bool              `json:"enabled"`
	ResponseStatus  int               `json:"response_status"`
	ResponseHeaders map[string]string `json:"response_headers"`
	ResponseBody    string            `json:"response_body"`
	ResponseDelayMS int               `json:"response_delay_ms"`
	SignatureScheme *string           `json:"signature_scheme"`
	SigningSecret   *string           `json:"signing_secret,omitempty"`
	JSONSchema      json.RawMessage   `json:"json_schema"`
	CreatedAt       time.Time         `json:"created_at"`
	UpdatedAt       time.Time         `json:"updated_at"`
}

// EndpointWithStats adds activity counters for list views.
type EndpointWithStats struct {
	Endpoint
	EventCount  int64      `json:"event_count"`
	LastEventAt *time.Time `json:"last_event_at"`
}

// EndpointResponse is the configurable simulated response.
type EndpointResponse struct {
	Status  int
	Headers map[string]string
	Body    string
	DelayMS int
}

const endpointColumns = `id, project_id, name, token, enabled, response_status, response_headers,
	response_body, response_delay_ms, signature_scheme, signing_secret, json_schema, created_at, updated_at`

func scanEndpoint(row pgx.Row, extra ...any) (Endpoint, error) {
	var e Endpoint
	dest := []any{&e.ID, &e.ProjectID, &e.Name, &e.Token, &e.Enabled, &e.ResponseStatus, &e.ResponseHeaders,
		&e.ResponseBody, &e.ResponseDelayMS, &e.SignatureScheme, &e.SigningSecret, &e.JSONSchema, &e.CreatedAt, &e.UpdatedAt}
	err := row.Scan(append(dest, extra...)...)
	if e.ResponseHeaders == nil {
		e.ResponseHeaders = map[string]string{}
	}
	return e, mapErr(err)
}

// CreateEndpoint inserts an endpoint with the default 200 OK response.
func (s *Store) CreateEndpoint(ctx context.Context, projectID uuid.UUID, name, token string) (Endpoint, error) {
	return scanEndpoint(s.pool.QueryRow(ctx,
		`INSERT INTO webhook_endpoints (project_id, name, token) VALUES ($1, $2, $3) RETURNING `+endpointColumns,
		projectID, name, token))
}

// ListEndpoints returns a project's endpoints with event counts, newest first.
func (s *Store) ListEndpoints(ctx context.Context, projectID uuid.UUID) ([]EndpointWithStats, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+prefixColumns("e", endpointColumns)+`,
		       COALESCE(st.cnt, 0), st.last_at
		FROM webhook_endpoints e
		LEFT JOIN LATERAL (
			SELECT count(*) AS cnt, max(received_at) AS last_at
			FROM webhook_events ev WHERE ev.endpoint_id = e.id
		) st ON true
		WHERE e.project_id = $1
		ORDER BY e.created_at DESC`, projectID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (EndpointWithStats, error) {
		var out EndpointWithStats
		var err error
		out.Endpoint, err = scanEndpoint(r, &out.EventCount, &out.LastEventAt)
		return out, err
	})
}

// GetEndpoint returns an endpoint within a project.
func (s *Store) GetEndpoint(ctx context.Context, projectID, id uuid.UUID) (Endpoint, error) {
	return scanEndpoint(s.pool.QueryRow(ctx,
		`SELECT `+endpointColumns+` FROM webhook_endpoints WHERE id = $1 AND project_id = $2`, id, projectID))
}

// GetEndpointByToken is used by the ingest service.
func (s *Store) GetEndpointByToken(ctx context.Context, token string) (Endpoint, error) {
	return scanEndpoint(s.pool.QueryRow(ctx,
		`SELECT `+endpointColumns+` FROM webhook_endpoints WHERE token = $1`, token))
}

// EndpointUpdate holds optional changes; nil fields are left untouched.
type EndpointUpdate struct {
	Name            *string
	Enabled         *bool
	ResponseStatus  *int
	ResponseHeaders map[string]string
	ResponseBody    *string
	ResponseDelayMS *int
}

// UpdateEndpoint applies the non-nil fields of u.
func (s *Store) UpdateEndpoint(ctx context.Context, projectID, id uuid.UUID, u EndpointUpdate) (Endpoint, error) {
	return scanEndpoint(s.pool.QueryRow(ctx, `
		UPDATE webhook_endpoints SET
			name              = COALESCE($3, name),
			enabled           = COALESCE($4, enabled),
			response_status   = COALESCE($5, response_status),
			response_headers  = COALESCE($6, response_headers),
			response_body     = COALESCE($7, response_body),
			response_delay_ms = COALESCE($8, response_delay_ms)
		WHERE id = $1 AND project_id = $2
		RETURNING `+endpointColumns,
		id, projectID, u.Name, u.Enabled, u.ResponseStatus, u.ResponseHeaders, u.ResponseBody, u.ResponseDelayMS))
}

// DeleteEndpoint deletes an endpoint and its events.
func (s *Store) DeleteEndpoint(ctx context.Context, projectID, id uuid.UUID) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM webhook_endpoints WHERE id = $1 AND project_id = $2`, id, projectID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func prefixColumns(alias, cols string) string {
	out := make([]byte, 0, len(cols)*2)
	field := true
	for i := 0; i < len(cols); i++ {
		c := cols[i]
		if field && c != ' ' && c != '\n' && c != '\t' {
			out = append(out, alias...)
			out = append(out, '.')
			field = false
		}
		out = append(out, c)
		if c == ',' {
			field = true
		}
	}
	return string(out)
}

// SetEndpointSchema stores (or, with nil, removes) the endpoint's JSON Schema.
func (s *Store) SetEndpointSchema(ctx context.Context, projectID, id uuid.UUID, raw json.RawMessage) (Endpoint, error) {
	var arg any
	if raw != nil {
		arg = []byte(raw)
	}
	return scanEndpoint(s.pool.QueryRow(ctx,
		`UPDATE webhook_endpoints SET json_schema = $3::jsonb WHERE id = $1 AND project_id = $2 RETURNING `+endpointColumns,
		id, projectID, arg))
}
