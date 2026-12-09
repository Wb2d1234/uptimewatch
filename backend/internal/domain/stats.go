package domain

import (
	"errors"
	"time"
)

var ErrInvalidRange = errors.New("invalid range")

type Range struct {
	Window time.Duration
	Bucket time.Duration
}

var ranges = map[string]Range{
	"24h": {Window: 24 * time.Hour, Bucket: 5 * time.Minute},
	"7d":  {Window: 7 * 24 * time.Hour, Bucket: time.Hour},
	"30d": {Window: 30 * 24 * time.Hour, Bucket: 6 * time.Hour},
}

func ParseRange(s string) (Range, error) {
	if s == "" {
		s = "24h"
	}
	r, ok := ranges[s]
	if !ok {
		return Range{}, ErrInvalidRange
	}
	return r, nil
}

type Check struct {
	ID         int64
	CheckedAt  time.Time
	StatusCode *int
	ResponseMs *int
	IsUp       bool
	Error      *string
}

type SeriesPoint struct {
	Bucket time.Time
	Total  int
	Failed int
	AvgMs  *int
	MaxMs  *int
}

type Incident struct {
	ID          int64
	StartedAt   time.Time
	ResolvedAt  *time.Time
	Reason      *string
	DurationSec int64
}

type UptimeRow struct {
	MonitorID     int64
	Name          string
	URL           string
	IsActive      bool
	LastIsUp      *bool
	Checks24h     int64
	Uptime24h     *float64
	Uptime7d      *float64
	Uptime30d     *float64
	AvgResponseMs *float64
	Incidents30d  int64
}
