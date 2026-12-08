package domain

// DueMonitor: монитор, захваченный планировщиком для проверки.
type DueMonitor struct {
	ID             int64
	URL            string
	TimeoutSec     int
	ExpectedStatus int
}

// CheckResult: итог одной проверки. Время записи ставит БД (now()).
type CheckResult struct {
	MonitorID  int64
	StatusCode *int
	ResponseMs *int
	IsUp       bool
	Error      *string
}
