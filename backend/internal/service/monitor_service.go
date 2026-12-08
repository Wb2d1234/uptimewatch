package service

import (
	"context"
	"strings"

	"github.com/Wb2d1234/uptimewatch/backend/internal/domain"
	"github.com/Wb2d1234/uptimewatch/backend/internal/repository"
	"github.com/Wb2d1234/uptimewatch/backend/internal/security"
)

type MonitorService struct {
	repo repository.MonitorRepository
}

func NewMonitorService(repo repository.MonitorRepository) *MonitorService {
	return &MonitorService{repo: repo}
}

func (s *MonitorService) prepare(ctx context.Context, m *domain.Monitor) error {
	m.Name = strings.TrimSpace(m.Name)
	m.URL = strings.TrimSpace(m.URL)
	if m.IntervalSec == 0 {
		m.IntervalSec = 60
	}
	if m.TimeoutSec == 0 {
		m.TimeoutSec = 10
	}
	if m.ExpectedStatus == 0 {
		m.ExpectedStatus = 200
	}
	return security.ValidateURL(ctx, m.URL)
}

func (s *MonitorService) Create(ctx context.Context, userID int64, m *domain.Monitor) (*domain.Monitor, error) {
	if err := s.prepare(ctx, m); err != nil {
		return nil, err
	}
	n, err := s.repo.CountByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	if n >= domain.MaxMonitorsPerUser {
		return nil, domain.ErrLimitReached
	}
	m.UserID = userID
	if err := s.repo.Create(ctx, m); err != nil {
		return nil, err
	}
	return m, nil
}

func (s *MonitorService) List(ctx context.Context, userID int64) ([]domain.Monitor, error) {
	return s.repo.ListByUser(ctx, userID)
}

func (s *MonitorService) Get(ctx context.Context, userID, id int64) (*domain.Monitor, error) {
	return s.repo.GetByID(ctx, userID, id)
}

func (s *MonitorService) Update(ctx context.Context, userID, id int64, m *domain.Monitor) (*domain.Monitor, error) {
	if err := s.prepare(ctx, m); err != nil {
		return nil, err
	}
	m.ID, m.UserID = id, userID
	if err := s.repo.Update(ctx, m); err != nil {
		return nil, err
	}
	return m, nil
}

func (s *MonitorService) Delete(ctx context.Context, userID, id int64) error {
	return s.repo.Delete(ctx, userID, id)
}
