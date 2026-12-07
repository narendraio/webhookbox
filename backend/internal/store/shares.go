package store

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Share is a read-only public link to one event. Only the token hash is stored.
type Share struct {
	ID              uuid.UUID `json:"id"`
	EventID         uuid.UUID `json:"event_id"`
	RedactSensitive bool      `json:"redact_sensitive"`
	ExpiresAt       time.Time `json:"expires_at"`
	CreatedAt       time.Time `json:"created_at"`
}

// SharedEvent is what a share link exposes.
type SharedEvent struct {
	Share
	Event        Event
	EndpointName string
	ProjectName  string
}

// CreateShare stores a share link for an event in the project.
func (s *Store) CreateShare(ctx context.Context, projectID, eventID, createdBy uuid.UUID, tokenHash []byte, expiresAt time.Time, redact bool) (Share, error) {
	var sh Share
	err := s.pool.QueryRow(ctx, `
		INSERT INTO event_shares (project_id, event_id, token_hash, redact_sensitive, created_by, expires_at)
		SELECT $1, $2, $3, $4, $5, $6
		WHERE EXISTS (SELECT 1 FROM webhook_events WHERE id = $2 AND project_id = $1)
		RETURNING id, event_id, redact_sensitive, expires_at, created_at`,
		projectID, eventID, tokenHash, redact, createdBy, expiresAt,
	).Scan(&sh.ID, &sh.EventID, &sh.RedactSensitive, &sh.ExpiresAt, &sh.CreatedAt)
	return sh, mapErr(err)
}

// ListShares returns the active share links of an event.
func (s *Store) ListShares(ctx context.Context, projectID, eventID uuid.UUID) ([]Share, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, event_id, redact_sensitive, expires_at, created_at FROM event_shares
		WHERE project_id = $1 AND event_id = $2 AND expires_at > now() ORDER BY created_at DESC`, projectID, eventID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Share, error) {
		var sh Share
		err := r.Scan(&sh.ID, &sh.EventID, &sh.RedactSensitive, &sh.ExpiresAt, &sh.CreatedAt)
		return sh, err
	})
}

// DeleteShare revokes a share link.
func (s *Store) DeleteShare(ctx context.Context, projectID, id uuid.UUID) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM event_shares WHERE id = $1 AND project_id = $2`, id, projectID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// GetSharedEvent resolves an unexpired share token to its event.
func (s *Store) GetSharedEvent(ctx context.Context, tokenHash []byte) (SharedEvent, error) {
	var out SharedEvent
	var eventID, projectID uuid.UUID
	err := s.pool.QueryRow(ctx, `
		SELECT sh.id, sh.event_id, sh.redact_sensitive, sh.expires_at, sh.created_at, sh.project_id, p.name
		FROM event_shares sh JOIN projects p ON p.id = sh.project_id
		WHERE sh.token_hash = $1 AND sh.expires_at > now()`, tokenHash,
	).Scan(&out.ID, &eventID, &out.RedactSensitive, &out.ExpiresAt, &out.CreatedAt, &projectID, &out.ProjectName)
	if err != nil {
		return out, mapErr(err)
	}
	out.EventID = eventID
	if out.Event, err = s.GetEvent(ctx, projectID, eventID); err != nil {
		return out, err
	}
	if ep, err := s.GetEndpoint(ctx, projectID, out.Event.EndpointID); err == nil {
		out.EndpointName = ep.Name
	}
	return out, nil
}
