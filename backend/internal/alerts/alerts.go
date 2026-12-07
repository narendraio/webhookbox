// Package alerts evaluates alert rules and delivers notifications.
package alerts

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/narendraio/webhookbox/backend/internal/store"
)

// Notification is a channel-independent alert message.
type Notification struct {
	Kind    string // "event", "status_class", "silence", "recovered", "test"
	Title   string
	Text    string
	Count   int64
	Latest  *Sample
	Link    string
	Scope   string
	Project string
	Alert   store.AlertRule
	SentAt  time.Time
}

// Sample describes the most recent matching request.
type Sample struct {
	Method     string    `json:"method"`
	Path       string    `json:"path"`
	Status     int       `json:"status"`
	Endpoint   string    `json:"endpoint"`
	ReceivedAt time.Time `json:"received_at"`
}

// Notifier delivers a notification to the alert's channel.
type Notifier interface {
	Send(ctx context.Context, n Notification) error
}

// Runner periodically evaluates every enabled alert.
type Runner struct {
	Store           *store.Store
	Notifier        Notifier
	Log             *slog.Logger
	DashboardOrigin string
	Interval        time.Duration
	Now             func() time.Time
}

// Run evaluates alerts every Interval until ctx is cancelled.
func (r *Runner) Run(ctx context.Context) {
	t := time.NewTicker(r.Interval)
	defer t.Stop()
	for {
		if err := r.Tick(ctx); err != nil && !errors.Is(err, context.Canceled) {
			r.Log.Error("alert evaluation failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

func (r *Runner) now() time.Time {
	if r.Now != nil {
		return r.Now()
	}
	return time.Now().UTC()
}

// Tick evaluates all enabled alerts once.
func (r *Runner) Tick(ctx context.Context) error {
	return r.Store.WithAlertLock(ctx, func(ctx context.Context, tx pgx.Tx, a store.AlertRule) error {
		n, err := r.evaluate(ctx, tx, a, r.now())
		if err != nil || n == nil {
			return err
		}
		sendErr := r.Notifier.Send(ctx, *n)
		var errText *string
		if sendErr != nil {
			s := sendErr.Error()
			errText = &s
			r.Log.Warn("alert delivery failed", "alert_id", a.ID, "error", sendErr)
		}
		if _, err := tx.Exec(ctx, `UPDATE alert_rules SET last_error = $2 WHERE id = $1`, a.ID, errText); err != nil {
			return err
		}
		return r.Store.RecordDelivery(ctx, a.ID, sendErr == nil, n.Title, errText, false)
	})
}

// evaluate decides whether alert a fires now, updates its state in tx and
// returns the notification to send (or nil).
func (r *Runner) evaluate(ctx context.Context, tx pgx.Tx, a store.AlertRule, now time.Time) (*Notification, error) {
	scope, project, err := r.scopeNames(ctx, tx, a)
	if err != nil {
		return nil, err
	}
	base := Notification{Kind: a.Trigger, Alert: a, Scope: scope, Project: project, SentAt: now, Link: r.link(a)}

	switch a.Trigger {
	case "event", "status_class":
		var class int
		if a.StatusClass != nil {
			class = *a.StatusClass
		}
		var count int64
		var latest Sample
		err := tx.QueryRow(ctx, `
			SELECT count(*) OVER (), ev.method, ev.path, ev.response_status, ep.name, ev.received_at
			FROM webhook_events ev JOIN webhook_endpoints ep ON ep.id = ev.endpoint_id
			WHERE ev.project_id = $1 AND ($2::uuid IS NULL OR ev.endpoint_id = $2)
			  AND ev.received_at > $3 AND ev.received_at <= $4
			  AND ($5 = 0 OR ev.response_status / 100 = $5)
			ORDER BY ev.received_at DESC LIMIT 1`,
			a.ProjectID, a.EndpointID, a.CheckedUntil, now, class,
		).Scan(&count, &latest.Method, &latest.Path, &latest.Status, &latest.Endpoint, &latest.ReceivedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			_, err = tx.Exec(ctx, `UPDATE alert_rules SET checked_until = $2 WHERE id = $1`, a.ID, now)
			return nil, err
		}
		if err != nil {
			return nil, err
		}
		if inCooldown(a, now) {
			return nil, nil // keep checked_until so the next notification covers these events
		}
		if _, err := tx.Exec(ctx,
			`UPDATE alert_rules SET checked_until = $2, last_triggered_at = $2 WHERE id = $1`, a.ID, now); err != nil {
			return nil, err
		}
		n := base
		n.Count, n.Latest = count, &latest
		if a.Trigger == "event" {
			n.Title = fmt.Sprintf("%d new %s on %s", count, plural(count, "request", "requests"), scope)
		} else {
			n.Title = fmt.Sprintf("%d %dxx %s on %s", count, class, plural(count, "response", "responses"), scope)
		}
		n.Text = fmt.Sprintf("Latest: %s %s → %d (%s)", latest.Method, latest.Path, latest.Status, latest.Endpoint)
		return &n, nil

	case "silence":
		var last *time.Time
		if err := tx.QueryRow(ctx, `
			SELECT max(received_at) FROM webhook_events
			WHERE project_id = $1 AND ($2::uuid IS NULL OR endpoint_id = $2)`,
			a.ProjectID, a.EndpointID).Scan(&last); err != nil {
			return nil, err
		}
		if a.SilenceNotified {
			if last != nil && a.LastTriggeredAt != nil && last.After(*a.LastTriggeredAt) {
				if _, err := tx.Exec(ctx, `UPDATE alert_rules SET silence_notified = false WHERE id = $1`, a.ID); err != nil {
					return nil, err
				}
				n := base
				n.Kind = "recovered"
				n.Title = "Requests resumed on " + scope
				n.Text = "WebhookBox is receiving requests again."
				return &n, nil
			}
			return nil, nil
		}
		baseline := a.CheckedUntil // when the rule was created or last edited
		if last != nil && last.After(baseline) {
			baseline = *last
		}
		if now.Sub(baseline) < time.Duration(*a.SilenceMinutes)*time.Minute {
			return nil, nil
		}
		if _, err := tx.Exec(ctx,
			`UPDATE alert_rules SET silence_notified = true, last_triggered_at = $2 WHERE id = $1`, a.ID, now); err != nil {
			return nil, err
		}
		n := base
		n.Title = fmt.Sprintf("No requests on %s for %d minutes", scope, *a.SilenceMinutes)
		if last != nil {
			n.Text = "Last request: " + last.UTC().Format(time.RFC1123)
		} else {
			n.Text = "No request has been received yet."
		}
		return &n, nil
	}
	return nil, fmt.Errorf("unknown trigger %q", a.Trigger)
}

func inCooldown(a store.AlertRule, now time.Time) bool {
	return a.LastTriggeredAt != nil && now.Before(a.LastTriggeredAt.Add(time.Duration(a.CooldownMinutes)*time.Minute))
}

func (r *Runner) scopeNames(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, a store.AlertRule) (scope, project string, err error) {
	var endpoint *string
	err = q.QueryRow(ctx, `
		SELECT p.name, (SELECT name FROM webhook_endpoints WHERE id = $2)
		FROM projects p WHERE p.id = $1`, a.ProjectID, a.EndpointID).Scan(&project, &endpoint)
	if endpoint != nil {
		return *endpoint, project, err
	}
	return "project " + project, project, err
}

func (r *Runner) link(a store.AlertRule) string {
	q := url.Values{}
	if a.EndpointID != nil {
		q.Set("endpoint", a.EndpointID.String())
	}
	if a.StatusClass != nil {
		q.Set("status", fmt.Sprintf("%dxx", *a.StatusClass))
	}
	u := r.DashboardOrigin + "/events"
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	return u
}

// TestNotification builds the message sent by the "Send test" button.
func TestNotification(a store.AlertRule, scope, project, dashboardOrigin string) Notification {
	return Notification{
		Kind: "test", Alert: a, Scope: scope, Project: project, SentAt: time.Now().UTC(),
		Title: "Test alert: " + a.Name,
		Text:  "This is a test from WebhookBox. Alerts for " + scope + " will be delivered here.",
		Link:  dashboardOrigin + "/alerts",
	}
}

// ScopeNames resolves display names for an alert (used by the API for tests).
func ScopeNames(ctx context.Context, st *store.Store, a store.AlertRule) (string, string, error) {
	return (&Runner{}).scopeNames(ctx, st.Pool(), a)
}

func plural(n int64, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}
