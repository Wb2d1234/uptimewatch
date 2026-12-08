package dto

import "time"

type MonitorRequest struct {
	Name           string `json:"name" binding:"required,max=100"`
	URL            string `json:"url" binding:"required,max=2048"`
	IntervalSec    int    `json:"interval_sec" binding:"omitempty,min=30,max=3600"`
	TimeoutSec     int    `json:"timeout_sec" binding:"omitempty,min=1,max=30"`
	ExpectedStatus int    `json:"expected_status" binding:"omitempty,min=100,max=599"`
	IsActive       *bool  `json:"is_active"`
}

type MonitorResponse struct {
	ID             int64     `json:"id"`
	Name           string    `json:"name"`
	URL            string    `json:"url"`
	IntervalSec    int       `json:"interval_sec"`
	TimeoutSec     int       `json:"timeout_sec"`
	ExpectedStatus int       `json:"expected_status"`
	IsActive       bool      `json:"is_active"`
	LastIsUp       *bool     `json:"last_is_up"`
	CreatedAt      time.Time `json:"created_at"`
}
