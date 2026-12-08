package store

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Project roles, from least to most privileged.
const (
	RoleViewer = "viewer"
	RoleEditor = "editor"
	RoleOwner  = "owner"
)

// RoleRank orders roles for "at least" checks.
func RoleRank(role string) int {
	switch role {
	case RoleOwner:
		return 3
	case RoleEditor:
		return 2
	case RoleViewer:
		return 1
	}
	return 0
}

// ErrInvitationInvalid covers unknown, expired, used and mismatched invitations.
var ErrInvitationInvalid = errors.New("invitation is invalid or expired")

// Member is a user's membership in a project.
type Member struct {
	UserID    uuid.UUID `json:"user_id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

// Invitation is a pending invite for an email address.
type Invitation struct {
	ID          uuid.UUID `json:"id"`
	ProjectID   uuid.UUID `json:"project_id"`
	ProjectName string    `json:"project_name,omitempty"`
	Email       string    `json:"email"`
	Role        string    `json:"role"`
	ExpiresAt   time.Time `json:"expires_at"`
	CreatedAt   time.Time `json:"created_at"`
}

// ProjectRole returns the user's role in the project, or ErrNotFound.
func (s *Store) ProjectRole(ctx context.Context, projectID, userID uuid.UUID) (string, error) {
	var role string
	err := s.pool.QueryRow(ctx,
		`SELECT role FROM project_members WHERE project_id = $1 AND user_id = $2`, projectID, userID).Scan(&role)
	return role, mapErr(err)
}

// ListMembers returns a project's members, owners first.
func (s *Store) ListMembers(ctx context.Context, projectID uuid.UUID) ([]Member, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT u.id, u.email, u.name, m.role, m.created_at
		FROM project_members m JOIN users u ON u.id = m.user_id
		WHERE m.project_id = $1
		ORDER BY CASE m.role WHEN 'owner' THEN 0 WHEN 'editor' THEN 1 ELSE 2 END, u.email`, projectID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Member, error) {
		var m Member
		err := r.Scan(&m.UserID, &m.Email, &m.Name, &m.Role, &m.CreatedAt)
		return m, err
	})
}

// AddMember adds a user to a project. ErrConflict if already a member.
func (s *Store) AddMember(ctx context.Context, projectID, userID uuid.UUID, role string) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO project_members (project_id, user_id, role) VALUES ($1, $2, $3)`, projectID, userID, role)
	return mapErr(err)
}

// UpdateMemberRole changes a member's role, refusing to remove the last owner.
func (s *Store) UpdateMemberRole(ctx context.Context, projectID, userID uuid.UUID, role string) error {
	return mapErr(pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := ensureAnotherOwner(ctx, tx, projectID, userID, role); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `UPDATE project_members SET role = $3 WHERE project_id = $1 AND user_id = $2`,
			projectID, userID, role)
		if err == nil && tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return err
	}))
}

// RemoveMember removes a member, refusing to remove the last owner.
func (s *Store) RemoveMember(ctx context.Context, projectID, userID uuid.UUID) error {
	return mapErr(pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := ensureAnotherOwner(ctx, tx, projectID, userID, ""); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `DELETE FROM project_members WHERE project_id = $1 AND user_id = $2`, projectID, userID)
		if err == nil && tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return err
	}))
}

// ErrLastOwner prevents leaving a project without an owner.
var ErrLastOwner = errors.New("a project must keep at least one owner")

// ensureAnotherOwner fails if userID is the only owner and would stop being one.
func ensureAnotherOwner(ctx context.Context, tx pgx.Tx, projectID, userID uuid.UUID, newRole string) error {
	if newRole == RoleOwner {
		return nil
	}
	var isOwner bool
	var owners int
	err := tx.QueryRow(ctx, `
		SELECT coalesce(bool_or(user_id = $2), false), count(*)
		FROM (SELECT user_id FROM project_members WHERE project_id = $1 AND role = 'owner' FOR UPDATE) o`,
		projectID, userID).Scan(&isOwner, &owners)
	if err != nil {
		return err
	}
	if isOwner && owners <= 1 {
		return ErrLastOwner
	}
	return nil
}

// CreateInvitation creates (or replaces) the pending invitation for email.
func (s *Store) CreateInvitation(ctx context.Context, projectID uuid.UUID, email, role string, invitedBy uuid.UUID, tokenHash []byte, expiresAt time.Time) (Invitation, error) {
	var inv Invitation
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx,
			`DELETE FROM project_invitations WHERE project_id = $1 AND email = $2 AND accepted_at IS NULL`,
			projectID, email); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `
			INSERT INTO project_invitations (project_id, email, role, token_hash, invited_by, expires_at)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING id, project_id, email, role, expires_at, created_at`,
			projectID, email, role, tokenHash, invitedBy, expiresAt,
		).Scan(&inv.ID, &inv.ProjectID, &inv.Email, &inv.Role, &inv.ExpiresAt, &inv.CreatedAt)
	})
	return inv, mapErr(err)
}

// ListInvitations returns pending, unexpired invitations.
func (s *Store) ListInvitations(ctx context.Context, projectID uuid.UUID) ([]Invitation, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, project_id, email, role, expires_at, created_at FROM project_invitations
		WHERE project_id = $1 AND accepted_at IS NULL AND expires_at > now() ORDER BY created_at DESC`, projectID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Invitation, error) {
		var i Invitation
		err := r.Scan(&i.ID, &i.ProjectID, &i.Email, &i.Role, &i.ExpiresAt, &i.CreatedAt)
		return i, err
	})
}

// DeleteInvitation revokes a pending invitation.
func (s *Store) DeleteInvitation(ctx context.Context, projectID, id uuid.UUID) error {
	tag, err := s.pool.Exec(ctx,
		`DELETE FROM project_invitations WHERE id = $1 AND project_id = $2 AND accepted_at IS NULL`, id, projectID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// GetInvitation looks up a pending invitation by token hash (for the accept page).
func (s *Store) GetInvitation(ctx context.Context, tokenHash []byte) (Invitation, error) {
	var i Invitation
	err := s.pool.QueryRow(ctx, `
		SELECT inv.id, inv.project_id, p.name, inv.email, inv.role, inv.expires_at, inv.created_at
		FROM project_invitations inv JOIN projects p ON p.id = inv.project_id
		WHERE inv.token_hash = $1 AND inv.accepted_at IS NULL AND inv.expires_at > now()`, tokenHash,
	).Scan(&i.ID, &i.ProjectID, &i.ProjectName, &i.Email, &i.Role, &i.ExpiresAt, &i.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return i, ErrInvitationInvalid
	}
	return i, err
}

// AcceptInvitation adds the user to the project if the invitation is valid
// and addressed to the user's email.
func (s *Store) AcceptInvitation(ctx context.Context, tokenHash []byte, user User) (Invitation, error) {
	var inv Invitation
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			SELECT inv.id, inv.project_id, p.name, inv.email, inv.role, inv.expires_at, inv.created_at
			FROM project_invitations inv JOIN projects p ON p.id = inv.project_id
			WHERE inv.token_hash = $1 AND inv.accepted_at IS NULL AND inv.expires_at > now()
			FOR UPDATE OF inv`, tokenHash,
		).Scan(&inv.ID, &inv.ProjectID, &inv.ProjectName, &inv.Email, &inv.Role, &inv.ExpiresAt, &inv.CreatedAt)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && inv.Email != user.Email) {
			return ErrInvitationInvalid
		}
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO project_members (project_id, user_id, role) VALUES ($1, $2, $3)
			ON CONFLICT (project_id, user_id) DO NOTHING`, inv.ProjectID, user.ID, inv.Role); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE project_invitations SET accepted_at = now() WHERE id = $1`, inv.ID)
		return err
	})
	if errors.Is(err, ErrInvitationInvalid) {
		return inv, err
	}
	return inv, mapErr(err)
}
