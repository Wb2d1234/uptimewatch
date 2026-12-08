package domain

import (
	"errors"
	"time"
)

const MaxMonitorsPerUser = 50

var ErrLimitReached = errors.New("monitor limit reached")

type Monitor struct {
	ID             int64
	UserID         int64
	Name           string
	URL            string
	IntervalSec    int
	TimeoutSec     int
	ExpectedStatus int
	IsActive       bool
	LastIsUp       *bool
	NextCheckAt    time.Time
	CreatedAt      time.Time
}
