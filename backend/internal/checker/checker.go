package checker

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/Wb2d1234/uptimewatch/backend/internal/domain"
	"github.com/Wb2d1234/uptimewatch/backend/internal/repository"
	"github.com/Wb2d1234/uptimewatch/backend/internal/security"
)

type Config struct {
	Workers       int
	Batch         int
	Tick          time.Duration
	ShutdownGrace time.Duration
}

type Checker struct {
	repo   repository.CheckRepository
	client *http.Client
	cfg    Config
}

func New(repo repository.CheckRepository, cfg Config) *Checker {
	dialer := &net.Dialer{
		Timeout:   10 * time.Second,
		KeepAlive: 30 * time.Second,
		Control:   security.SafeDialControl,
	}
	transport := &http.Transport{
		Proxy:               nil,
		DialContext:         dialer.DialContext,
		TLSHandshakeTimeout: 10 * time.Second,
		DisableKeepAlives:   true,
	}
	client := &http.Client{
		Transport: transport,
		CheckRedirect: func(_ *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("stopped after 5 redirects")
			}
			return nil
		},
	}
	return &Checker{repo: repo, client: client, cfg: cfg}
}

func (c *Checker) Run(ctx context.Context) {
	workCtx, cancelWork := context.WithCancel(context.Background())
	defer cancelWork()

	jobs := make(chan domain.DueMonitor)
	var wg sync.WaitGroup
	for i := 0; i < c.cfg.Workers; i++ {
		wg.Add(1)
		go c.worker(workCtx, jobs, &wg)
	}
	slog.Info("checker started", "workers", c.cfg.Workers, "tick", c.cfg.Tick)

	ticker := time.NewTicker(c.cfg.Tick)
	defer ticker.Stop()

	c.tick(ctx, jobs)
loop:
	for {
		select {
		case <-ctx.Done():
			break loop
		case <-ticker.C:
			c.tick(ctx, jobs)
		}
	}

	close(jobs)
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(c.cfg.ShutdownGrace):
		slog.Warn("checker: grace period exceeded, cancelling in-flight checks")
		cancelWork()
		<-done
	}
	slog.Info("checker stopped")
}

func (c *Checker) tick(ctx context.Context, jobs chan<- domain.DueMonitor) {
	claimCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	due, err := c.repo.ClaimDue(claimCtx, c.cfg.Batch)
	if err != nil {
		if ctx.Err() == nil {
			slog.Error("checker: claim", "err", err)
		}
		return
	}
	for _, m := range due {
		select {
		case jobs <- m:
		case <-ctx.Done():
			return
		}
	}
}

func (c *Checker) worker(ctx context.Context, jobs <-chan domain.DueMonitor, wg *sync.WaitGroup) {
	defer wg.Done()
	for m := range jobs {
		res := c.check(ctx, m)
		if ctx.Err() != nil {
			continue
		}

		saveCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		err := c.repo.SaveResult(saveCtx, res)
		cancel()
		if err != nil {
			slog.Error("checker: save", "monitor_id", m.ID, "err", err)
			continue
		}
		slog.Info("check", "monitor_id", m.ID, "up", res.IsUp, "status", deref(res.StatusCode), "ms", deref(res.ResponseMs))
	}
}

func (c *Checker) check(ctx context.Context, m domain.DueMonitor) domain.CheckResult {
	res := domain.CheckResult{MonitorID: m.ID}

	ctx, cancel := context.WithTimeout(ctx, time.Duration(m.TimeoutSec)*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, m.URL, nil)
	if err != nil {
		res.Error = errStr(err.Error())
		return res
	}
	req.Header.Set("User-Agent", "UptimeWatch/1.0")

	start := time.Now()
	resp, err := c.client.Do(req)
	elapsed := int(time.Since(start).Milliseconds())
	if err != nil {
		msg := err.Error()
		if errors.Is(err, context.DeadlineExceeded) {
			msg = fmt.Sprintf("timeout after %ds", m.TimeoutSec)
		}
		res.Error = errStr(msg)
		return res
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))

	code := resp.StatusCode
	res.StatusCode = &code
	res.ResponseMs = &elapsed
	res.IsUp = code == m.ExpectedStatus
	if !res.IsUp {
		res.Error = errStr(fmt.Sprintf("unexpected status %d (expected %d)", code, m.ExpectedStatus))
	}
	return res
}

func errStr(s string) *string {
	r := []rune(s)
	if len(r) > 500 {
		s = string(r[:500])
	}
	return &s
}

func deref(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}
