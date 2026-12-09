package httptransport_test

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Wb2d1234/uptimewatch/backend/internal/domain"
	"github.com/Wb2d1234/uptimewatch/backend/internal/repository"
)

var (
	_ repository.UserRepository    = (*fakeUsers)(nil)
	_ repository.MonitorRepository = (*fakeMonitors)(nil)
)

type fakeUsers struct {
	mu   sync.Mutex
	seq  int64
	byID map[int64]*domain.User
}

func newFakeUsers() *fakeUsers { return &fakeUsers{byID: map[int64]*domain.User{}} }

func (f *fakeUsers) Create(_ context.Context, email, hash string) (*domain.User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, u := range f.byID {
		if strings.EqualFold(u.Email, email) {
			return nil, domain.ErrEmailTaken
		}
	}
	f.seq++
	u := &domain.User{ID: f.seq, Email: email, PasswordHash: hash, CreatedAt: time.Now()}
	f.byID[u.ID] = u
	cp := *u
	return &cp, nil
}

func (f *fakeUsers) GetByEmail(_ context.Context, email string) (*domain.User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, u := range f.byID {
		if strings.EqualFold(u.Email, email) {
			cp := *u
			return &cp, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (f *fakeUsers) GetByID(_ context.Context, id int64) (*domain.User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	u, ok := f.byID[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	cp := *u
	return &cp, nil
}

type fakeMonitors struct {
	mu    sync.Mutex
	seq   int64
	items map[int64]*domain.Monitor
}

func newFakeMonitors() *fakeMonitors { return &fakeMonitors{items: map[int64]*domain.Monitor{}} }

func (f *fakeMonitors) Create(_ context.Context, m *domain.Monitor) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.seq++
	m.ID = f.seq
	m.CreatedAt = time.Now()
	m.NextCheckAt = m.CreatedAt
	cp := *m
	f.items[m.ID] = &cp
	return nil
}

func (f *fakeMonitors) ListByUser(_ context.Context, userID int64) ([]domain.Monitor, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	list := make([]domain.Monitor, 0)
	for _, m := range f.items {
		if m.UserID == userID {
			list = append(list, *m)
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ID > list[j].ID })
	return list, nil
}

func (f *fakeMonitors) CountByUser(_ context.Context, userID int64) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, m := range f.items {
		if m.UserID == userID {
			n++
		}
	}
	return n, nil
}

func (f *fakeMonitors) GetByID(_ context.Context, userID, id int64) (*domain.Monitor, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	m, ok := f.items[id]
	if !ok || m.UserID != userID {
		return nil, domain.ErrNotFound
	}
	cp := *m
	return &cp, nil
}

func (f *fakeMonitors) Update(_ context.Context, m *domain.Monitor) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	cur, ok := f.items[m.ID]
	if !ok || cur.UserID != m.UserID {
		return domain.ErrNotFound
	}
	cur.Name, cur.URL = m.Name, m.URL
	cur.IntervalSec, cur.TimeoutSec, cur.ExpectedStatus = m.IntervalSec, m.TimeoutSec, m.ExpectedStatus
	cur.IsActive = m.IsActive
	*m = *cur
	return nil
}

func (f *fakeMonitors) Delete(_ context.Context, userID, id int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	m, ok := f.items[id]
	if !ok || m.UserID != userID {
		return domain.ErrNotFound
	}
	delete(f.items, id)
	return nil
}
