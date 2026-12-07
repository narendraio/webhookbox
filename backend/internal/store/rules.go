package store

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/narendraio/webhookbox/backend/internal/rules"
)

const ruleColumns = `id, name, enabled, match_mode, conditions, every_nth, probability,
	response_status, response_headers, response_body, response_delay_ms`

func scanRule(row pgx.Row) (rules.Rule, error) {
	var r rules.Rule
	var conds []byte
	err := row.Scan(&r.ID, &r.Name, &r.Enabled, &r.MatchMode, &conds, &r.EveryNth, &r.Probability,
		&r.ResponseStatus, &r.ResponseHeaders, &r.ResponseBody, &r.ResponseDelayMS)
	if err != nil {
		return r, mapErr(err)
	}
	if err := json.Unmarshal(conds, &r.Conditions); err != nil {
		return r, err
	}
	if r.Conditions == nil {
		r.Conditions = []rules.Condition{}
	}
	if r.ResponseHeaders == nil {
		r.ResponseHeaders = map[string]string{}
	}
	return r, nil
}

// ListRules returns an endpoint's rules in evaluation order.
func (s *Store) ListRules(ctx context.Context, endpointID uuid.UUID) ([]rules.Rule, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+ruleColumns+` FROM endpoint_rules WHERE endpoint_id = $1 ORDER BY position, created_at`, endpointID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (rules.Rule, error) { return scanRule(r) })
}

// ReplaceRules atomically replaces an endpoint's rule list (ids are reassigned).
func (s *Store) ReplaceRules(ctx context.Context, projectID, endpointID uuid.UUID, list []rules.Rule) ([]rules.Rule, error) {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var exists bool
		if err := tx.QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM webhook_endpoints WHERE id = $1 AND project_id = $2 FOR UPDATE)`,
			endpointID, projectID).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return ErrNotFound
		}
		if _, err := tx.Exec(ctx, `DELETE FROM endpoint_rules WHERE endpoint_id = $1`, endpointID); err != nil {
			return err
		}
		for i, r := range list {
			conds, _ := json.Marshal(r.Conditions)
			headers := r.ResponseHeaders
			if headers == nil {
				headers = map[string]string{}
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO endpoint_rules (endpoint_id, position, name, enabled, match_mode, conditions, every_nth,
					probability, response_status, response_headers, response_body, response_delay_ms)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
				endpointID, i, r.Name, r.Enabled, r.MatchMode, conds, r.EveryNth, r.Probability,
				r.ResponseStatus, headers, r.ResponseBody, r.ResponseDelayMS); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, mapErr(err)
	}
	return s.ListRules(ctx, endpointID)
}

// NextRequestNumber increments and returns the endpoint's request counter.
func (s *Store) NextRequestNumber(ctx context.Context, endpointID uuid.UUID) (int64, error) {
	var n int64
	err := s.pool.QueryRow(ctx,
		`UPDATE webhook_endpoints SET request_count = request_count + 1 WHERE id = $1 RETURNING request_count`,
		endpointID).Scan(&n)
	return n, mapErr(err)
}
