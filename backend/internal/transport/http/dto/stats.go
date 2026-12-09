package dto

import "time"

type CheckResponse struct {
	ID         int64     `json:"id"`
	CheckedAt  time.Time `json:"checked_at"`
	StatusCode *int      `json:"status_code"`
	ResponseMs *int      `json:"response_ms"`
	IsUp       bool      `json:"is_up"`
	Error      *string   `json:"error"`
}

type SeriesPointResponse struct {
	Bucket time.Time `json:"bucket"`
	Total  int       `json:"total"`
	Failed int       `json:"failed"`
	AvgMs  *int      `json:"avg_ms"`
	MaxMs  *int      `json:"max_ms"`
}

type IncidentResponse struct {
	ID          int64      `json:"id"`
	StartedAt   time.Time  `json:"started_at"`
	ResolvedAt  *time.Time `json:"resolved_at"`
	Reason      *string    `json:"reason"`
	DurationSec int64      `json:"duration_sec"`
}

type UptimeRowResponse struct {
	MonitorID     int64    `json:"monitor_id"`
	Name          string   `json:"name"`
	URL           string   `json:"url"`
	IsActive      bool     `json:"is_active"`
	LastIsUp      *bool    `json:"last_is_up"`
	Checks24h     int64    `json:"checks_24h"`
	Uptime24h     *float64 `json:"uptime_24h"`
	Uptime7d      *float64 `json:"uptime_7d"`
	Uptime30d     *float64 `json:"uptime_30d"`
	AvgResponseMs *float64 `json:"avg_response_ms"`
	Incidents30d  int64    `json:"incidents_30d"`
}
