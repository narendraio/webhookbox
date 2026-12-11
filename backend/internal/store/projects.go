package store

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Project groups endpoints, events, replays and API keys.
type Project struct {
	ID        uuid.UUID `json:"id"`
	OwnerID   uuid.UUID `json:"owner_id"`
	Name      string    `json:"name"`
	Role      string    `json:"role,omitempty"` // the caller's role, when listed for a user
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ProjectSettings holds per-project configuration.
type ProjectSettings struct {
	ProjectID     uuid.UUID `json:"project_id"`
	RetentionDays int       `json:"retention_days"`
	UpdatedAt     time.Time `json:"updated_at"`
}

const projectColumns = `id, owner_id, name, created_at, updated_at`

func scanProject(row pgx.Row) (Project, error) {
	var p Project
	err := row.Scan(&p.ID, &p.OwnerID, &p.Name, &p.CreatedAt, &p.UpdatedAt)
	return p, mapErr(err)
}

func createProject(ctx context.Context, tx pgx.Tx, ownerID uuid.UUID, name string, retentionDays int) (Project, error) {
	p, err := scanProject(tx.QueryRow(ctx,
		`INSERT INTO projects (owner_id, name) VALUES ($1, $2) RETURNING `+projectColumns, ownerID, name))
	if err != nil {
		return p, err
	}
	if _, err = tx.Exec(ctx,
		`INSERT INTO project_settings (project_id, retention_days) VALUES ($1, $2)`, p.ID, retentionDays); err != nil {
		return p, err
	}
	_, err = tx.Exec(ctx,
		`INSERT INTO project_members (project_id, user_id, role) VALUES ($1, $2, 'owner')`, p.ID, ownerID)
	p.Role = RoleOwner
	return p, err
}

// CreateProject creates a project with default settings.
func (s *Store) CreateProject(ctx context.Context, ownerID uuid.UUID, name string, retentionDays int) (Project, error) {
	var p Project
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		p, err = createProject(ctx, tx, ownerID, name, retentionDays)
		return err
	})
	return p, mapErr(err)
}

// ListProjects returns the projects userID is a member of, with their role, oldest first.
func (s *Store) ListProjects(ctx context.Context, userID uuid.UUID) ([]Project, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT p.id, p.owner_id, p.name, p.created_at, p.updated_at, m.role
		FROM projects p JOIN project_members m ON m.project_id = p.id
		WHERE m.user_id = $1 ORDER BY p.created_at, p.id`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Project, error) {
		var p Project
		err := r.Scan(&p.ID, &p.OwnerID, &p.Name, &p.CreatedAt, &p.UpdatedAt, &p.Role)
		return p, err
	})
}

// GetProject returns a project by id.
func (s *Store) GetProject(ctx context.Context, id uuid.UUID) (Project, error) {
	return scanProject(s.pool.QueryRow(ctx, `SELECT `+projectColumns+` FROM projects WHERE id = $1`, id))
}

// RenameProject updates a project's name.
func (s *Store) RenameProject(ctx context.Context, id uuid.UUID, name string) (Project, error) {
	return scanProject(s.pool.QueryRow(ctx,
		`UPDATE projects SET name = $2 WHERE id = $1 RETURNING `+projectColumns, id, name))
}

// DeleteProject deletes a project and everything in it.
func (s *Store) DeleteProject(ctx context.Context, id uuid.UUID) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM projects WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// GetSettings returns a project's settings.
func (s *Store) GetSettings(ctx context.Context, projectID uuid.UUID) (ProjectSettings, error) {
	var ps ProjectSettings
	err := s.pool.QueryRow(ctx,
		`SELECT project_id, retention_days, updated_at FROM project_settings WHERE project_id = $1`, projectID,
	).Scan(&ps.ProjectID, &ps.RetentionDays, &ps.UpdatedAt)
	return ps, mapErr(err)
}

// UpdateSettings updates a project's settings.
func (s *Store) UpdateSettings(ctx context.Context, projectID uuid.UUID, retentionDays int) (ProjectSettings, error) {
	var ps ProjectSettings
	err := s.pool.QueryRow(ctx,
		`UPDATE project_settings SET retention_days = $2 WHERE project_id = $1
		 RETURNING project_id, retention_days, updated_at`, projectID, retentionDays,
	).Scan(&ps.ProjectID, &ps.RetentionDays, &ps.UpdatedAt)
	return ps, mapErr(err)
}
