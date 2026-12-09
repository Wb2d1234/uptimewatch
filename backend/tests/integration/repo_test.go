package integration

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/Wb2d1234/uptimewatch/backend/internal/domain"
	"github.com/Wb2d1234/uptimewatch/backend/internal/repository"
)

func TestUserRepo_EmailIsCaseInsensitiveUnique(t *testing.T) {
	reset(t)
	ctx := context.Background()
	repo := repository.NewUserRepo(pool)

	if _, err := repo.Create(ctx, "Ivan@Example.com", "h"); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Create(ctx, "ivan@example.com", "h"); !errors.Is(err, domain.ErrEmailTaken) {
		t.Fatalf("err = %v, want ErrEmailTaken", err)
	}
	if _, err := repo.GetByEmail(ctx, "IVAN@EXAMPLE.COM"); err != nil {
		t.Fatalf("lookup in other case failed: %v", err)
	}
}

func TestMonitorRepo_OwnershipEnforcedInSQL(t *testing.T) {
	reset(t)
	ctx := context.Background()
	repo := repository.NewMonitorRepo(pool)
	owner := newUser(t, "owner@example.com")
	stranger := newUser(t, "stranger@example.com")
	m := newMonitor(t, owner, "mine", true)

	if _, err := repo.GetByID(ctx, stranger, m.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("GetByID by stranger: %v", err)
	}
	if err := repo.Delete(ctx, stranger, m.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Delete by stranger: %v", err)
	}
	hijack := *m
	hijack.UserID = stranger
	hijack.Name = "hijacked"
	if err := repo.Update(ctx, &hijack); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Update by stranger: %v", err)
	}
	if list, _ := repo.ListByUser(ctx, stranger); len(list) != 0 {
		t.Fatalf("stranger sees %d monitors", len(list))
	}
	got, err := repo.GetByID(ctx, owner, m.ID)
	if err != nil || got.Name != "mine" {
		t.Fatalf("owner lost access or data changed: %v %+v", err, got)
	}
}

func TestMonitorRepo_DeleteCascades(t *testing.T) {
	reset(t)
	ctx := context.Background()
	u := newUser(t, "u@example.com")
	m := newMonitor(t, u, "m", true)

	checks := repository.NewCheckRepo(pool)
	msg := "boom"
	if err := checks.SaveResult(ctx, domain.CheckResult{MonitorID: m.ID, IsUp: false, Error: &msg}); err != nil {
		t.Fatal(err)
	}
	if count(t, `SELECT count(*) FROM checks`) != 1 || count(t, `SELECT count(*) FROM incidents`) != 1 {
		t.Fatal("setup failed: expected 1 check and 1 incident")
	}

	if err := repository.NewMonitorRepo(pool).Delete(ctx, u, m.ID); err != nil {
		t.Fatal(err)
	}
	if count(t, `SELECT count(*) FROM checks`) != 0 || count(t, `SELECT count(*) FROM incidents`) != 0 {
		t.Fatal("checks/incidents must be deleted with the monitor (ON DELETE CASCADE)")
	}
}

func TestCheckRepo_ClaimDue(t *testing.T) {
	reset(t)
	ctx := context.Background()
	repo := repository.NewCheckRepo(pool)
	u := newUser(t, "u@example.com")
	active := newMonitor(t, u, "active", true)
	newMonitor(t, u, "paused", false)

	got, err := repo.ClaimDue(ctx, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != active.ID {
		t.Fatalf("claimed %+v, want only the active monitor", got)
	}

	again, err := repo.ClaimDue(ctx, 10)
	if err != nil || len(again) != 0 {
		t.Fatalf("second claim = %v (err %v), want empty", again, err)
	}
	if count(t, `SELECT count(*) FROM monitors WHERE id = $1 AND next_check_at > now() + interval '25 seconds'`, active.ID) != 1 {
		t.Fatal("next_check_at was not moved forward by interval_sec")
	}
}

func TestCheckRepo_ClaimDueConcurrentNoDuplicates(t *testing.T) {
	reset(t)
	const total = 30
	u := newUser(t, "u@example.com")
	for i := 0; i < total; i++ {
		newMonitor(t, u, "m", true)
	}

	repo := repository.NewCheckRepo(pool)
	var mu sync.Mutex
	seen := map[int64]int{}

	var wg sync.WaitGroup
	for w := 0; w < 6; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				got, err := repo.ClaimDue(context.Background(), 5)
				if err != nil {
					t.Errorf("claim: %v", err)
					return
				}
				if len(got) == 0 {
					return
				}
				mu.Lock()
				for _, m := range got {
					seen[m.ID]++
				}
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	if len(seen) != total {
		t.Fatalf("claimed %d distinct monitors, want %d", len(seen), total)
	}
	for id, n := range seen {
		if n != 1 {
			t.Fatalf("monitor %d claimed %d times", id, n)
		}
	}
}

func TestCheckRepo_SaveResult_IncidentLifecycle(t *testing.T) {
	reset(t)
	ctx := context.Background()
	checks := repository.NewCheckRepo(pool)
	stats := repository.NewStatsRepo(pool)
	u := newUser(t, "u@example.com")
	m := newMonitor(t, u, "m", true)

	code, ms, msg := 500, 50, "unexpected status 500 (expected 200)"
	down := domain.CheckResult{MonitorID: m.ID, StatusCode: &code, ResponseMs: &ms, IsUp: false, Error: &msg}
	okCode := 200
	up := domain.CheckResult{MonitorID: m.ID, StatusCode: &okCode, ResponseMs: &ms, IsUp: true}

	save := func(r domain.CheckResult) {
		t.Helper()
		if err := checks.SaveResult(ctx, r); err != nil {
			t.Fatal(err)
		}
	}
	open := func() int {
		return count(t, `SELECT count(*) FROM incidents WHERE monitor_id = $1 AND resolved_at IS NULL`, m.ID)
	}

	save(down)
	save(down)
	if open() != 1 || count(t, `SELECT count(*) FROM incidents`) != 1 {
		t.Fatal("two failures must produce exactly one open incident")
	}
	if count(t, `SELECT count(*) FROM checks WHERE monitor_id = $1`, m.ID) != 2 {
		t.Fatal("both checks must be stored")
	}
	if count(t, `SELECT count(*) FROM monitors WHERE id = $1 AND last_is_up = false`, m.ID) != 1 {
		t.Fatal("last_is_up must be false")
	}

	save(up)
	if open() != 0 || count(t, `SELECT count(*) FROM incidents WHERE resolved_at IS NOT NULL`) != 1 {
		t.Fatal("recovery must resolve the incident")
	}
	if count(t, `SELECT count(*) FROM monitors WHERE id = $1 AND last_is_up = true`, m.ID) != 1 {
		t.Fatal("last_is_up must be true")
	}

	save(down)
	list, err := stats.Incidents(ctx, m.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].ResolvedAt != nil || list[1].ResolvedAt == nil {
		t.Fatalf("incidents = %+v, want [open, resolved] newest first", list)
	}
}

func TestCheckRepo_SaveResult_DeletedMonitorIsIgnored(t *testing.T) {
	reset(t)
	err := repository.NewCheckRepo(pool).SaveResult(context.Background(),
		domain.CheckResult{MonitorID: 999999, IsUp: true})
	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
}

func TestStatsRepo_RecentChecksOrderAndLimit(t *testing.T) {
	reset(t)
	u := newUser(t, "u@example.com")
	m := newMonitor(t, u, "m", true)
	for i := 1; i <= 5; i++ {
		insertCheck(t, m.ID, time.Duration(i)*time.Minute, true, 100)
	}

	list, err := repository.NewStatsRepo(pool).RecentChecks(context.Background(), m.ID, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 3 {
		t.Fatalf("len = %d, want 3", len(list))
	}
	for i := 1; i < len(list); i++ {
		if list[i].CheckedAt.After(list[i-1].CheckedAt) {
			t.Fatal("checks must be ordered newest first")
		}
	}
}

func TestStatsRepo_Series(t *testing.T) {
	reset(t)
	u := newUser(t, "u@example.com")
	m := newMonitor(t, u, "m", true)
	insertCheck(t, m.ID, 1*time.Minute, true, 100)
	insertCheck(t, m.ID, 2*time.Minute, true, 200)
	insertCheck(t, m.ID, 3*time.Minute, true, 300)
	insertCheck(t, m.ID, 4*time.Minute, false, -1)
	insertCheck(t, m.ID, 48*time.Hour, true, 9999)

	rng, _ := domain.ParseRange("24h")
	pts, err := repository.NewStatsRepo(pool).Series(context.Background(), m.ID, rng)
	if err != nil {
		t.Fatal(err)
	}

	total, failed, maxMs := 0, 0, 0
	for _, p := range pts {
		total += p.Total
		failed += p.Failed
		if p.MaxMs != nil && *p.MaxMs > maxMs {
			maxMs = *p.MaxMs
		}
	}
	if total != 4 || failed != 1 || maxMs != 300 {
		t.Fatalf("total=%d failed=%d max=%d, want 4/1/300", total, failed, maxMs)
	}
}

func TestStatsRepo_UptimeReport(t *testing.T) {
	reset(t)
	ctx := context.Background()
	u := newUser(t, "u@example.com")
	other := newUser(t, "other@example.com")

	a := newMonitor(t, u, "A", true)
	b := newMonitor(t, u, "B (no checks)", true)
	c := newMonitor(t, other, "C (other user)", true)

	insertCheck(t, a.ID, 1*time.Hour, true, 100)
	insertCheck(t, a.ID, 2*time.Hour, true, 200)
	insertCheck(t, a.ID, 3*time.Hour, true, 300)
	insertCheck(t, a.ID, 4*time.Hour, false, -1)
	insertCheck(t, a.ID, 72*time.Hour, true, 400)
	insertCheck(t, a.ID, 20*24*time.Hour, true, 500)
	insertCheck(t, a.ID, 40*24*time.Hour, false, -1)
	insertCheck(t, c.ID, 1*time.Hour, true, 10)

	_, err := pool.Exec(ctx, `
		INSERT INTO incidents (monitor_id, started_at, resolved_at, reason) VALUES
		($1, now() - interval '2 days',  now() - interval '2 days' + interval '5 minutes', 'in window'),
		($1, now() - interval '40 days', now() - interval '40 days' + interval '1 minute', 'too old')`, a.ID)
	if err != nil {
		t.Fatal(err)
	}

	rows, err := repository.NewStatsRepo(pool).UptimeReport(ctx, u)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("rows = %d, want 2 (other user's monitor must not appear)", len(rows))
	}

	ra, rb := rows[0], rows[1]
	if ra.MonitorID != a.ID || rb.MonitorID != b.ID {
		t.Fatalf("order = %d, %d; want %d, %d", ra.MonitorID, rb.MonitorID, a.ID, b.ID)
	}

	if ra.Checks24h != 4 {
		t.Errorf("checks_24h = %d, want 4", ra.Checks24h)
	}
	if !near(ra.Uptime24h, 75.00) {
		t.Errorf("uptime_24h = %v, want 75", ra.Uptime24h)
	}
	if !near(ra.Uptime7d, 80.00) {
		t.Errorf("uptime_7d = %v, want 80", ra.Uptime7d)
	}
	if !near(ra.Uptime30d, 83.33) {
		t.Errorf("uptime_30d = %v, want 83.33", ra.Uptime30d)
	}
	if !near(ra.AvgResponseMs, 300) {
		t.Errorf("avg_response_ms = %v, want 300", ra.AvgResponseMs)
	}
	if ra.Incidents30d != 1 {
		t.Errorf("incidents_30d = %d, want 1", ra.Incidents30d)
	}

	if rb.Checks24h != 0 || rb.Uptime24h != nil || rb.Uptime7d != nil || rb.Uptime30d != nil || rb.AvgResponseMs != nil {
		t.Errorf("monitor without checks must have NULL stats: %+v", rb)
	}
}
