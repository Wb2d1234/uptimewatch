CREATE INDEX idx_checks_monitor_time ON checks (monitor_id, checked_at DESC);
CREATE INDEX idx_monitors_due ON monitors (next_check_at) WHERE is_active;
CREATE INDEX idx_monitors_user ON monitors (user_id);
CREATE UNIQUE INDEX uq_incidents_open ON incidents (monitor_id) WHERE resolved_at IS NULL;
CREATE INDEX idx_incidents_monitor_time ON incidents (monitor_id, started_at DESC);