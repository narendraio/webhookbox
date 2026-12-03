package store

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Event is a captured HTTP request. Events are immutable once stored.
type Event struct {
	ID              uuid.UUID           `json:"id"`
	EndpointID      uuid.UUID           `json:"endpoint_id"`
	ProjectID       uuid.UUID           `json:"project_id"`
	Method          string              `json:"method"`
	Path            string              `json:"path"`
	Query           map[string][]string `json:"query"`
	Headers         map[string][]string `json:"headers"`
	Body            []byte              `json:"-"`
	BodySize        int                 `json:"body_size"`
	ContentType     string              `json:"content_type"`
	SourceIP        string              `json:"source_ip"`
	ResponseStatus  int                 `json:"response_status"`
	DurationUS      int64               `json:"duration_us"`
	SignatureValid  *bool               `json:"signature_valid"`
	MatchedRuleID   *uuid.UUID          `json:"matched_rule_id"`
	MatchedRuleName *string             `json:"matched_rule_name"`
	SchemaValid     *bool               `json:"schema_valid"`
	SchemaErrors    json.RawMessage     `json:"schema_errors"`
	ReceivedAt      time.Time           `json:"received_at"`
}

// EventSummary is the list representation of an event (no headers or body).
type EventSummary struct {
	ID              uuid.UUID `json:"id"`
	EndpointID      uuid.UUID `json:"endpoint_id"`
	ProjectID       uuid.UUID `json:"project_id"`
	EndpointName    string    `json:"endpoint_name"`
	Method          string    `json:"method"`
	Path            string    `json:"path"`
	BodySize        int       `json:"body_size"`
	ContentType     string    `json:"content_type"`
	SourceIP        string    `json:"source_ip"`
	ResponseStatus  int       `json:"response_status"`
	DurationUS      int64     `json:"duration_us"`
	MatchedRuleName *string   `json:"matched_rule_name"`
	SchemaValid     *bool     `json:"schema_valid"`
	ReceivedAt      time.Time `json:"received_at"`
}

const eventColumns = `id, endpoint_id, project_id, method, path, query, headers, body, body_size, content_type,
	source_ip, response_status, duration_us, signature_valid, matched_rule_id, matched_rule_name, schema_valid, schema_errors, received_at`

func scanEvent(row pgx.Row) (Event, error) {
	var e Event
	err := row.Scan(&e.ID, &e.EndpointID, &e.ProjectID, &e.Method, &e.Path, &e.Query, &e.Headers, &e.Body,
		&e.BodySize, &e.ContentType, &e.SourceIP, &e.ResponseStatus, &e.DurationUS, &e.SignatureValid, &e.MatchedRuleID, &e.MatchedRuleName, &e.SchemaValid, &e.SchemaErrors, &e.ReceivedAt)
	return e, mapErr(err)
}

// InsertEvent stores a captured request and fills in its id and timestamps.
func (s *Store) InsertEvent(ctx context.Context, e *Event) error {
	if e.Body == nil {
		e.Body = []byte{} // the column is NOT NULL; nil would encode as NULL
	}
	return s.pool.QueryRow(ctx, `
		INSERT INTO webhook_events (endpoint_id, project_id, method, path, query, headers, body, body_size,
			content_type, source_ip, response_status, duration_us, signature_valid, matched_rule_id,
			matched_rule_name, schema_valid, schema_errors, received_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17::jsonb, $18)
		RETURNING id`,
		e.EndpointID, e.ProjectID, e.Method, e.Path, e.Query, e.Headers, e.Body, e.BodySize, e.ContentType,
		e.SourceIP, e.ResponseStatus, e.DurationUS, e.SignatureValid, e.MatchedRuleID, e.MatchedRuleName, e.SchemaValid, nullableJSON(e.SchemaErrors), e.ReceivedAt,
	).Scan(&e.ID)
}

// EventFilter narrows an event listing. Zero values mean "no filter".
type EventFilter struct {
	EndpointID    *uuid.UUID
	Method        string
	StatusClass   int // 2 for 2xx, 4 for 4xx, …
	Status        int // exact status
	From, To      *time.Time
	Query         string // free text in path, headers or body
	SchemaInvalid bool   // only events that failed schema validation
	Page          int    // 1-based
	PerPage       int
}

// ListEvents returns one page of event summaries and the total count.
func (s *Store) ListEvents(ctx context.Context, projectID uuid.UUID, f EventFilter) ([]EventSummary, int64, error) {
	where, args := buildEventWhere(projectID, f)

	var total int64
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM webhook_events ev WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	args = append(args, f.PerPage, (f.Page-1)*f.PerPage)
	rows, err := s.pool.Query(ctx, fmt.Sprintf(`
		SELECT ev.id, ev.endpoint_id, ev.project_id, ep.name, ev.method, ev.path, ev.body_size, ev.content_type,
		       ev.source_ip, ev.response_status, ev.duration_us, ev.matched_rule_name, ev.schema_valid, ev.received_at
		FROM webhook_events ev JOIN webhook_endpoints ep ON ep.id = ev.endpoint_id
		WHERE %s
		ORDER BY ev.received_at DESC, ev.id DESC
		LIMIT $%d OFFSET $%d`, where, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (EventSummary, error) {
		var e EventSummary
		err := r.Scan(&e.ID, &e.EndpointID, &e.ProjectID, &e.EndpointName, &e.Method, &e.Path, &e.BodySize,
			&e.ContentType, &e.SourceIP, &e.ResponseStatus, &e.DurationUS, &e.MatchedRuleName, &e.SchemaValid, &e.ReceivedAt)
		return e, err
	})
	return list, total, err
}

func buildEventWhere(projectID uuid.UUID, f EventFilter) (string, []any) {
	conds := []string{"ev.project_id = $1"}
	args := []any{projectID}
	add := func(cond string, v any) {
		args = append(args, v)
		conds = append(conds, fmt.Sprintf(cond, len(args)))
	}
	if f.EndpointID != nil {
		add("ev.endpoint_id = $%d", *f.EndpointID)
	}
	if f.Method != "" {
		add("ev.method = $%d", strings.ToUpper(f.Method))
	}
	if f.Status != 0 {
		add("ev.response_status = $%d", f.Status)
	} else if f.StatusClass != 0 {
		add("ev.response_status / 100 = $%d", f.StatusClass)
	}
	if f.From != nil {
		add("ev.received_at >= $%d", *f.From)
	}
	if f.To != nil {
		add("ev.received_at <= $%d", *f.To)
	}
	if f.SchemaInvalid {
		conds = append(conds, "ev.schema_valid = false")
	}
	if q := strings.TrimSpace(f.Query); q != "" {
		pattern := "%" + escapeLike(q) + "%"
		add("(ev.path ILIKE $%[1]d OR ev.headers::text ILIKE $%[1]d OR encode(ev.body, 'escape') ILIKE $%[1]d)", pattern)
	}
	return strings.Join(conds, " AND "), args
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

// GetEvent returns one event with headers and body.
func (s *Store) GetEvent(ctx context.Context, projectID, id uuid.UUID) (Event, error) {
	return scanEvent(s.pool.QueryRow(ctx,
		`SELECT `+eventColumns+` FROM webhook_events WHERE id = $1 AND project_id = $2`, id, projectID))
}

// DeleteEvent deletes one event.
func (s *Store) DeleteEvent(ctx context.Context, projectID, id uuid.UUID) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM webhook_events WHERE id = $1 AND project_id = $2`, id, projectID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ClearEvents deletes all events of a project, or of one endpoint.
func (s *Store) ClearEvents(ctx context.Context, projectID uuid.UUID, endpointID *uuid.UUID) (int64, error) {
	tag, err := s.pool.Exec(ctx,
		`DELETE FROM webhook_events WHERE project_id = $1 AND ($2::uuid IS NULL OR endpoint_id = $2)`,
		projectID, endpointID)
	return tag.RowsAffected(), err
}

// ProjectStats summarises recent activity for the overview page.
type ProjectStats struct {
	Endpoints        int64 `json:"endpoints"`
	EnabledEndpoints int64 `json:"enabled_endpoints"`
	Events24h        int64 `json:"events_24h"`
	Success24h       int64 `json:"success_24h"`
	EventsTotal      int64 `json:"events_total"`
	Hourly           []int `json:"hourly"` // last 24 hours, oldest first
}

// GetProjectStats computes overview counters.
func (s *Store) GetProjectStats(ctx context.Context, projectID uuid.UUID) (ProjectStats, error) {
	var st ProjectStats
	err := s.pool.QueryRow(ctx, `
		SELECT
			(SELECT count(*) FROM webhook_endpoints WHERE project_id = $1),
			(SELECT count(*) FROM webhook_endpoints WHERE project_id = $1 AND enabled),
			(SELECT count(*) FROM webhook_events WHERE project_id = $1 AND received_at > now() - interval '24 hours'),
			(SELECT count(*) FROM webhook_events WHERE project_id = $1 AND received_at > now() - interval '24 hours'
				AND response_status BETWEEN 200 AND 299),
			(SELECT count(*) FROM webhook_events WHERE project_id = $1)`, projectID,
	).Scan(&st.Endpoints, &st.EnabledEndpoints, &st.Events24h, &st.Success24h, &st.EventsTotal)
	if err != nil {
		return st, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT h.bucket, count(ev.id)
		FROM generate_series(date_trunc('hour', now()) - interval '23 hours', date_trunc('hour', now()), interval '1 hour') AS h(bucket)
		LEFT JOIN webhook_events ev ON ev.project_id = $1
			AND ev.received_at >= date_trunc('hour', now()) - interval '23 hours'
			AND date_trunc('hour', ev.received_at) = h.bucket
		GROUP BY h.bucket ORDER BY h.bucket`, projectID)
	if err != nil {
		return st, err
	}
	defer rows.Close()
	for rows.Next() {
		var bucket time.Time
		var n int
		if err := rows.Scan(&bucket, &n); err != nil {
			return st, err
		}
		st.Hourly = append(st.Hourly, n)
	}
	return st, rows.Err()
}

func nullableJSON(raw json.RawMessage) any {
	if raw == nil {
		return nil
	}
	return []byte(raw)
}
