package store

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// AlertRule notifies a channel when webhook activity (or its absence) matches.
type AlertRule struct {
	ID              uuid.UUID  `json:"id"`
	ProjectID       uuid.UUID  `json:"project_id"`
	EndpointID      *uuid.UUID `json:"endpoint_id"`
	Name            string     `json:"name"`
	Enabled         bool       `json:"enabled"`
	Trigger         string     `json:"trigger"`
	StatusClass     *int       `json:"status_class"`
	SilenceMinutes  *int       `json:"silence_minutes"`
	Channel         string     `json:"channel"`
	Target          string     `json:"target"`
	CooldownMinutes int        `json:"cooldown_minutes"`
	CheckedUntil    time.Time  `json:"-"`
	SilenceNotified bool       `json:"silence_notified"`
	LastTriggeredAt *time.Time `json:"last_triggered_at"`
	LastError       *string    `json:"last_error"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// AlertDelivery is one notification attempt.
type AlertDelivery struct {
	ID        uuid.UUID `json:"id"`
	AlertID   uuid.UUID `json:"alert_id"`
	Success   bool      `json:"success"`
	Message   string    `json:"message"`
	Error     *string   `json:"error"`
	IsTest    bool      `json:"is_test"`
	CreatedAt time.Time `json:"created_at"`
}

const alertColumns = `id, project_id, endpoint_id, name, enabled, trigger, status_class, silence_minutes, channel,
	target, cooldown_minutes, checked_until, silence_notified, last_triggered_at, last_error, created_at, updated_at`

func scanAlert(row pgx.Row) (AlertRule, error) {
	var a AlertRule
	err := row.Scan(&a.ID, &a.ProjectID, &a.EndpointID, &a.Name, &a.Enabled, &a.Trigger, &a.StatusClass,
		&a.SilenceMinutes, &a.Channel, &a.Target, &a.CooldownMinutes, &a.CheckedUntil, &a.SilenceNotified,
		&a.LastTriggeredAt, &a.LastError, &a.CreatedAt, &a.UpdatedAt)
	return a, mapErr(err)
}

// AlertInput holds user-editable fields.
type AlertInput struct {
	EndpointID      *uuid.UUID
	Name            string
	Enabled         bool
	Trigger         string
	StatusClass     *int
	SilenceMinutes  *int
	Channel         string
	Target          string
	CooldownMinutes int
}

// CreateAlert inserts an alert rule. Evaluation starts from now.
func (s *Store) CreateAlert(ctx context.Context, projectID uuid.UUID, in AlertInput) (AlertRule, error) {
	return scanAlert(s.pool.QueryRow(ctx, `
		INSERT INTO alert_rules (project_id, endpoint_id, name, enabled, trigger, status_class, silence_minutes,
			channel, target, cooldown_minutes)
		SELECT $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
		WHERE $2::uuid IS NULL OR EXISTS (SELECT 1 FROM webhook_endpoints WHERE id = $2 AND project_id = $1)
		RETURNING `+alertColumns,
		projectID, in.EndpointID, in.Name, in.Enabled, in.Trigger, in.StatusClass, in.SilenceMinutes,
		in.Channel, in.Target, in.CooldownMinutes))
}

// UpdateAlert replaces the editable fields. Evaluation state resets so a
// changed rule does not fire for activity that happened before the edit.
func (s *Store) UpdateAlert(ctx context.Context, projectID, id uuid.UUID, in AlertInput) (AlertRule, error) {
	return scanAlert(s.pool.QueryRow(ctx, `
		UPDATE alert_rules SET endpoint_id = $3, name = $4, enabled = $5, trigger = $6, status_class = $7,
			silence_minutes = $8, channel = $9, target = $10, cooldown_minutes = $11,
			checked_until = now(), silence_notified = false, last_error = NULL
		WHERE id = $1 AND project_id = $2
		  AND ($3::uuid IS NULL OR EXISTS (SELECT 1 FROM webhook_endpoints WHERE id = $3 AND project_id = $2))
		RETURNING `+alertColumns,
		id, projectID, in.EndpointID, in.Name, in.Enabled, in.Trigger, in.StatusClass, in.SilenceMinutes,
		in.Channel, in.Target, in.CooldownMinutes))
}

// ListAlerts returns a project's alert rules.
func (s *Store) ListAlerts(ctx context.Context, projectID uuid.UUID) ([]AlertRule, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+alertColumns+` FROM alert_rules WHERE project_id = $1 ORDER BY created_at`, projectID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (AlertRule, error) { return scanAlert(r) })
}

// GetAlert returns one alert rule in a project.
func (s *Store) GetAlert(ctx context.Context, projectID, id uuid.UUID) (AlertRule, error) {
	return scanAlert(s.pool.QueryRow(ctx,
		`SELECT `+alertColumns+` FROM alert_rules WHERE id = $1 AND project_id = $2`, id, projectID))
}

// DeleteAlert deletes an alert rule.
func (s *Store) DeleteAlert(ctx context.Context, projectID, id uuid.UUID) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM alert_rules WHERE id = $1 AND project_id = $2`, id, projectID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// RecordDelivery stores a delivery attempt and keeps the last 50 per alert.
func (s *Store) RecordDelivery(ctx context.Context, alertID uuid.UUID, success bool, message string, deliveryErr *string, isTest bool) error {
	_, err := s.pool.Exec(ctx, `
		WITH ins AS (
			INSERT INTO alert_deliveries (alert_id, success, message, error, is_test) VALUES ($1, $2, $3, $4, $5)
		)
		DELETE FROM alert_deliveries WHERE alert_id = $1 AND id NOT IN (
			SELECT id FROM alert_deliveries WHERE alert_id = $1 ORDER BY created_at DESC LIMIT 49
		)`, alertID, success, message, deliveryErr, isTest)
	return err
}

// ListDeliveries returns recent delivery attempts for an alert.
func (s *Store) ListDeliveries(ctx context.Context, alertID uuid.UUID) ([]AlertDelivery, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, alert_id, success, message, error, is_test, created_at FROM alert_deliveries
		WHERE alert_id = $1 ORDER BY created_at DESC LIMIT 50`, alertID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (AlertDelivery, error) {
		var d AlertDelivery
		err := r.Scan(&d.ID, &d.AlertID, &d.Success, &d.Message, &d.Error, &d.IsTest, &d.CreatedAt)
		return d, err
	})
}

// WithAlertLock runs fn for each enabled alert, holding a row lock so several
// workers never evaluate the same alert concurrently (SKIP LOCKED). NO KEY UPDATE
// still lets alert_deliveries rows reference the alert (FK checks take KEY SHARE).
func (s *Store) WithAlertLock(ctx context.Context, fn func(ctx context.Context, tx pgx.Tx, a AlertRule) error) error {
	rows, err := s.pool.Query(ctx, `SELECT id FROM alert_rules WHERE enabled`)
	if err != nil {
		return err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return err
	}
	for _, id := range ids {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
			a, err := scanAlert(tx.QueryRow(ctx,
				`SELECT `+alertColumns+` FROM alert_rules WHERE id = $1 AND enabled FOR NO KEY UPDATE SKIP LOCKED`, id))
			if err == ErrNotFound {
				return nil // deleted, disabled or locked by another worker
			}
			if err != nil {
				return err
			}
			return fn(ctx, tx, a)
		})
		if err != nil {
			return err
		}
	}
	return nil
}
