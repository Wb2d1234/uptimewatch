package service

import (
	"context"

	"github.com/Wb2d1234/uptimewatch/backend/internal/domain"
	"github.com/Wb2d1234/uptimewatch/backend/internal/repository"
)

type StatsService struct {
	monitors repository.MonitorRepository
	stats    repository.StatsRepository
}

func NewStatsService(monitors repository.MonitorRepository, stats repository.StatsRepository) *StatsService {
	return &StatsService{monitors: monitors, stats: stats}
}

func (s *StatsService) owns(ctx context.Context, userID, monitorID int64) error {
	_, err := s.monitors.GetByID(ctx, userID, monitorID)
	return err
}

func (s *StatsService) Series(ctx context.Context, userID, monitorID int64, rng domain.Range) ([]domain.SeriesPoint, error) {
	if err := s.owns(ctx, userID, monitorID); err != nil {
		return nil, err
	}
	return s.stats.Series(ctx, monitorID, rng)
}

func (s *StatsService) RecentChecks(ctx context.Context, userID, monitorID int64, limit int) ([]domain.Check, error) {
	if err := s.owns(ctx, userID, monitorID); err != nil {
		return nil, err
	}
	return s.stats.RecentChecks(ctx, monitorID, limit)
}

func (s *StatsService) Incidents(ctx context.Context, userID, monitorID int64, limit int) ([]domain.Incident, error) {
	if err := s.owns(ctx, userID, monitorID); err != nil {
		return nil, err
	}
	return s.stats.Incidents(ctx, monitorID, limit)
}

func (s *StatsService) UptimeReport(ctx context.Context, userID int64) ([]domain.UptimeRow, error) {
	return s.stats.UptimeReport(ctx, userID)
}
