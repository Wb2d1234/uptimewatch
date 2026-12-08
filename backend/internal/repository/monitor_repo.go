package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Wb2d1234/uptimewatch/backend/internal/domain"
)

type MonitorRepository interface {
	Create(ctx context.Context, m *domain.Monitor) error
	ListByUser(ctx context.Context, userID int64) ([]domain.Monitor, error)
	CountByUser(ctx context.Context, userID int64) (int, error)
	GetByID(ctx context.Context, userID, id int64) (*domain.Monitor, error)
	Update(ctx context.Context, m *domain.Monitor) error
	Delete(ctx context.Context, userID, id int64) error
}

type monitorRepo struct {
	db *pgxpool.Pool
}

func NewMonitorRepo(db *pgxpool.Pool) MonitorRepository {
	return &monitorRepo{db: db}
}

const monitorCols = `id, user_id, name, url, interval_sec, timeout_sec, expected_status,
	is_active, last_is_up, next_check_at, created_at`

func scanMonitor(row pgx.Row, m *domain.Monitor) error {
	return row.Scan(&m.ID, &m.UserID, &m.Name, &m.URL, &m.IntervalSec, &m.TimeoutSec,
		&m.ExpectedStatus, &m.IsActive, &m.LastIsUp, &m.NextCheckAt, &m.CreatedAt)
}

func (r *monitorRepo) Create(ctx context.Context, m *domain.Monitor) error {
	row := r.db.QueryRow(ctx,
		`INSERT INTO monitors (user_id, name, url, interval_sec, timeout_sec, expected_status, is_active)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 RETURNING `+monitorCols,
		m.UserID, m.Name, m.URL, m.IntervalSec, m.TimeoutSec, m.ExpectedStatus, m.IsActive)
	return scanMonitor(row, m)
}

func (r *monitorRepo) ListByUser(ctx context.Context, userID int64) ([]domain.Monitor, error) {
	rows, err := r.db.Query(ctx,
		`SELECT `+monitorCols+` FROM monitors WHERE user_id = $1 ORDER BY created_at DESC, id DESC`,
		userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]domain.Monitor, 0)
	for rows.Next() {
		var m domain.Monitor
		if err := scanMonitor(rows, &m); err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	return list, rows.Err()
}

func (r *monitorRepo) CountByUser(ctx context.Context, userID int64) (int, error) {
	var n int
	err := r.db.QueryRow(ctx, `SELECT count(*) FROM monitors WHERE user_id = $1`, userID).Scan(&n)
	return n, err
}

func (r *monitorRepo) GetByID(ctx context.Context, userID, id int64) (*domain.Monitor, error) {
	m := &domain.Monitor{}
	row := r.db.QueryRow(ctx,
		`SELECT `+monitorCols+` FROM monitors WHERE id = $1 AND user_id = $2`, id, userID)
	if err := scanMonitor(row, m); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return m, nil
}

func (r *monitorRepo) Update(ctx context.Context, m *domain.Monitor) error {
	row := r.db.QueryRow(ctx,
		`UPDATE monitors
		    SET name = $3, url = $4, interval_sec = $5, timeout_sec = $6,
		        expected_status = $7, is_active = $8
		  WHERE id = $1 AND user_id = $2
		RETURNING `+monitorCols,
		m.ID, m.UserID, m.Name, m.URL, m.IntervalSec, m.TimeoutSec, m.ExpectedStatus, m.IsActive)
	if err := scanMonitor(row, m); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		return err
	}
	return nil
}

func (r *monitorRepo) Delete(ctx context.Context, userID, id int64) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM monitors WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
