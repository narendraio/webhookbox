package store

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// APIKey is a project-scoped credential for programmatic access.
type APIKey struct {
	ID         uuid.UUID  `json:"id"`
	ProjectID  uuid.UUID  `json:"project_id"`
	CreatedBy  *uuid.UUID `json:"created_by"`
	Name       string     `json:"name"`
	Prefix     string     `json:"prefix"`
	LastUsedAt *time.Time `json:"last_used_at"`
	ExpiresAt  *time.Time `json:"expires_at"`
	RevokedAt  *time.Time `json:"revoked_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

const apiKeyColumns = `id, project_id, created_by, name, prefix, last_used_at, expires_at, revoked_at, created_at, updated_at`

func scanAPIKey(row pgx.Row) (APIKey, error) {
	var k APIKey
	err := row.Scan(&k.ID, &k.ProjectID, &k.CreatedBy, &k.Name, &k.Prefix, &k.LastUsedAt,
		&k.ExpiresAt, &k.RevokedAt, &k.CreatedAt, &k.UpdatedAt)
	return k, mapErr(err)
}

// CreateAPIKey stores a new API key hash.
func (s *Store) CreateAPIKey(ctx context.Context, projectID, createdBy uuid.UUID, name, prefix string, hash []byte, expiresAt *time.Time) (APIKey, error) {
	return scanAPIKey(s.pool.QueryRow(ctx,
		`INSERT INTO api_keys (project_id, created_by, name, prefix, key_hash, expires_at)
		 VALUES ($1, $2, $3, $4, $5, $6) RETURNING `+apiKeyColumns,
		projectID, createdBy, name, prefix, hash, expiresAt))
}

// ListAPIKeys returns all keys for a project, newest first.
func (s *Store) ListAPIKeys(ctx context.Context, projectID uuid.UUID) ([]APIKey, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+apiKeyColumns+` FROM api_keys WHERE project_id = $1 ORDER BY created_at DESC`, projectID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (APIKey, error) { return scanAPIKey(r) })
}

// RevokeAPIKey marks a key revoked. Revoking twice is a no-op.
func (s *Store) RevokeAPIKey(ctx context.Context, projectID, keyID uuid.UUID) error {
	tag, err := s.pool.Exec(ctx,
		`UPDATE api_keys SET revoked_at = COALESCE(revoked_at, now()) WHERE id = $1 AND project_id = $2`,
		keyID, projectID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// AuthenticateAPIKey returns the active key matching hash and records its use.
func (s *Store) AuthenticateAPIKey(ctx context.Context, hash []byte) (APIKey, error) {
	return scanAPIKey(s.pool.QueryRow(ctx,
		`UPDATE api_keys SET last_used_at = now()
		 WHERE key_hash = $1 AND revoked_at IS NULL AND (expires_at IS NULL OR expires_at > now())
		 RETURNING `+apiKeyColumns, hash))
}
