package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Wb2d1234/uptimewatch/backend/internal/domain"
)

type StatsRepository interface {
	RecentChecks(ctx context.Context, monitorID int64, limit int) ([]domain.Check, error)
	Series(ctx context.Context, monitorID int64, rng domain.Range) ([]domain.SeriesPoint, error)
	Incidents(ctx context.Context, monitorID int64, limit int) ([]domain.Incident, error)
	UptimeReport(ctx context.Context, userID int64) ([]domain.UptimeRow, error)
}

type statsRepo struct {
	db *pgxpool.Pool
}

func NewStatsRepo(db *pgxpool.Pool) StatsRepository {
	return &statsRepo{db: db}
}

func (r *statsRepo) RecentChecks(ctx context.Context, monitorID int64, limit int) ([]domain.Check, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, checked_at, status_code, response_ms, is_up, error
		  FROM checks
		 WHERE monitor_id = $1
		 ORDER BY checked_at DESC, id DESC
		 LIMIT $2`, monitorID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]domain.Check, 0)
	for rows.Next() {
		var c domain.Check
		if err := rows.Scan(&c.ID, &c.CheckedAt, &c.StatusCode, &c.ResponseMs, &c.IsUp, &c.Error); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}

func (r *statsRepo) Series(ctx context.Context, monitorID int64, rng domain.Range) ([]domain.SeriesPoint, error) {
	rows, err := r.db.Query(ctx, `
		SELECT date_bin(make_interval(secs => $2::float8), checked_at, TIMESTAMPTZ '2000-01-01') AS bucket,
		       COUNT(*)                                  AS total,
		       COUNT(*) FILTER (WHERE NOT is_up)         AS failed,
		       ROUND(AVG(response_ms))::int              AS avg_ms,
		       MAX(response_ms)                          AS max_ms
		  FROM checks
		 WHERE monitor_id = $1
		   AND checked_at >= now() - make_interval(secs => $3::float8)
		 GROUP BY bucket
		 ORDER BY bucket`,
		monitorID, rng.Bucket.Seconds(), rng.Window.Seconds())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]domain.SeriesPoint, 0)
	for rows.Next() {
		var p domain.SeriesPoint
		if err := rows.Scan(&p.Bucket, &p.Total, &p.Failed, &p.AvgMs, &p.MaxMs); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

func (r *statsRepo) Incidents(ctx context.Context, monitorID int64, limit int) ([]domain.Incident, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, started_at, resolved_at, reason,
		       EXTRACT(EPOCH FROM (COALESCE(resolved_at, now()) - started_at))::bigint AS duration_sec
		  FROM incidents
		 WHERE monitor_id = $1
		 ORDER BY started_at DESC, id DESC
		 LIMIT $2`, monitorID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]domain.Incident, 0)
	for rows.Next() {
		var i domain.Incident
		if err := rows.Scan(&i.ID, &i.StartedAt, &i.ResolvedAt, &i.Reason, &i.DurationSec); err != nil {
			return nil, err
		}
		list = append(list, i)
	}
	return list, rows.Err()
}

func (r *statsRepo) UptimeReport(ctx context.Context, userID int64) ([]domain.UptimeRow, error) {
	rows, err := r.db.Query(ctx, `
		SELECT m.id, m.name, m.url, m.is_active, m.last_is_up,
		       COUNT(c.id) FILTER (WHERE c.checked_at >= now() - interval '24 hours') AS checks_24h,
		       ROUND(100.0 * COUNT(c.id) FILTER (WHERE c.is_up AND c.checked_at >= now() - interval '24 hours')
		             / NULLIF(COUNT(c.id) FILTER (WHERE c.checked_at >= now() - interval '24 hours'), 0), 2)::float8 AS uptime_24h,
		       ROUND(100.0 * COUNT(c.id) FILTER (WHERE c.is_up AND c.checked_at >= now() - interval '7 days')
		             / NULLIF(COUNT(c.id) FILTER (WHERE c.checked_at >= now() - interval '7 days'), 0), 2)::float8   AS uptime_7d,
		       ROUND(100.0 * COUNT(c.id) FILTER (WHERE c.is_up)
		             / NULLIF(COUNT(c.id), 0), 2)::float8                                                           AS uptime_30d,
		       ROUND(AVG(c.response_ms) FILTER (WHERE c.is_up), 0)::float8                                          AS avg_response_ms,
		       (SELECT COUNT(*) FROM incidents i
		         WHERE i.monitor_id = m.id AND i.started_at >= now() - interval '30 days')                          AS incidents_30d
		  FROM monitors m
		  LEFT JOIN checks c
		         ON c.monitor_id = m.id AND c.checked_at >= now() - interval '30 days'
		 WHERE m.user_id = $1
		 GROUP BY m.id
		 ORDER BY uptime_30d NULLS LAST, m.name`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]domain.UptimeRow, 0)
	for rows.Next() {
		var u domain.UptimeRow
		if err := rows.Scan(&u.MonitorID, &u.Name, &u.URL, &u.IsActive, &u.LastIsUp,
			&u.Checks24h, &u.Uptime24h, &u.Uptime7d, &u.Uptime30d, &u.AvgResponseMs, &u.Incidents30d); err != nil {
			return nil, err
		}
		list = append(list, u)
	}
	return list, rows.Err()
}
