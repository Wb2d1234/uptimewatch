package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Wb2d1234/uptimewatch/backend/internal/domain"
)

type CheckRepository interface {
	ClaimDue(ctx context.Context, limit int) ([]domain.DueMonitor, error)
	SaveResult(ctx context.Context, res domain.CheckResult) error
}

type checkRepo struct {
	db *pgxpool.Pool
}

func NewCheckRepo(db *pgxpool.Pool) CheckRepository {
	return &checkRepo{db: db}
}

func (r *checkRepo) ClaimDue(ctx context.Context, limit int) ([]domain.DueMonitor, error) {
	rows, err := r.db.Query(ctx, `
		UPDATE monitors
		   SET next_check_at = now() + interval_sec * interval '1 second'
		 WHERE id IN (
		       SELECT id FROM monitors
		        WHERE is_active AND next_check_at <= now()
		        ORDER BY next_check_at
		        LIMIT $1
		        FOR UPDATE SKIP LOCKED)
		RETURNING id, url, timeout_sec, expected_status`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.DueMonitor
	for rows.Next() {
		var m domain.DueMonitor
		if err := rows.Scan(&m.ID, &m.URL, &m.TimeoutSec, &m.ExpectedStatus); err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	return list, rows.Err()
}

func (r *checkRepo) SaveResult(ctx context.Context, res domain.CheckResult) error {
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx,
			`INSERT INTO checks (monitor_id, status_code, response_ms, is_up, error)
			 VALUES ($1, $2, $3, $4, $5)`,
			res.MonitorID, res.StatusCode, res.ResponseMs, res.IsUp, res.Error); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx,
			`UPDATE monitors SET last_is_up = $2 WHERE id = $1`,
			res.MonitorID, res.IsUp); err != nil {
			return err
		}
		if res.IsUp {
			_, err := tx.Exec(ctx,
				`UPDATE incidents SET resolved_at = now()
				  WHERE monitor_id = $1 AND resolved_at IS NULL`, res.MonitorID)
			return err
		}
		_, err := tx.Exec(ctx,
			`INSERT INTO incidents (monitor_id, reason)
			 VALUES ($1, COALESCE($2::text, 'check failed'))
			 ON CONFLICT (monitor_id) WHERE resolved_at IS NULL DO NOTHING`,
			res.MonitorID, res.Error)
		return err
	})

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return nil
	}
	return err
}
