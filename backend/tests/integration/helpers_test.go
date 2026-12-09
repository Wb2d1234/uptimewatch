package integration

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/Wb2d1234/uptimewatch/backend/internal/domain"
	"github.com/Wb2d1234/uptimewatch/backend/internal/repository"
)

func reset(t *testing.T) {
	t.Helper()
	_, err := pool.Exec(context.Background(),
		`TRUNCATE incidents, checks, monitors, users RESTART IDENTITY CASCADE`)
	if err != nil {
		t.Fatal(err)
	}
}

func newUser(t *testing.T, email string) int64 {
	t.Helper()
	u, err := repository.NewUserRepo(pool).Create(context.Background(), email, "hash")
	if err != nil {
		t.Fatal(err)
	}
	return u.ID
}

func newMonitor(t *testing.T, userID int64, name string, active bool) *domain.Monitor {
	t.Helper()
	m := &domain.Monitor{
		UserID: userID, Name: name, URL: "https://example.com",
		IntervalSec: 30, TimeoutSec: 10, ExpectedStatus: 200, IsActive: active,
	}
	if err := repository.NewMonitorRepo(pool).Create(context.Background(), m); err != nil {
		t.Fatal(err)
	}
	return m
}

func insertCheck(t *testing.T, monitorID int64, ago time.Duration, up bool, ms int) {
	t.Helper()
	var code, resp any
	if ms >= 0 {
		code, resp = 200, ms
	}
	_, err := pool.Exec(context.Background(),
		`INSERT INTO checks (monitor_id, checked_at, status_code, response_ms, is_up)
		 VALUES ($1, now() - make_interval(secs => $2::float8), $3, $4, $5)`,
		monitorID, ago.Seconds(), code, resp, up)
	if err != nil {
		t.Fatal(err)
	}
}

func count(t *testing.T, query string, args ...any) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), query, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func near(got *float64, want float64) bool {
	return got != nil && math.Abs(*got-want) < 0.005
}
