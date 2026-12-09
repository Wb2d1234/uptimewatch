export interface User {
  id: number;
  email: string;
}

export interface AuthRequest {
  email: string;
  password: string;
}

export interface AuthResponse {
  token: string;
  user: User;
}

export interface Monitor {
  id: number;
  name: string;
  url: string;
  interval_sec: number;
  timeout_sec: number;
  expected_status: number;
  is_active: boolean;
  last_is_up: boolean | null; // null = ещё не проверялся
  created_at: string;
}

export interface MonitorRequest {
  name: string;
  url: string;
  interval_sec: number;
  timeout_sec: number;
  expected_status: number;
  is_active: boolean;
}
export type Range = '24h' | '7d' | '30d';

export interface Check {
  id: number;
  checked_at: string;
  status_code: number | null;
  response_ms: number | null;
  is_up: boolean;
  error: string | null;
}

export interface SeriesPoint {
  bucket: string;
  total: number;
  failed: number;
  avg_ms: number | null;
  max_ms: number | null;
}

export interface Incident {
  id: number;
  started_at: string;
  resolved_at: string | null;
  reason: string | null;
  duration_sec: number;
}

export interface UptimeRow {
  monitor_id: number;
  name: string;
  url: string;
  is_active: boolean;
  last_is_up: boolean | null;
  checks_24h: number;
  uptime_24h: number | null;
  uptime_7d: number | null;
  uptime_30d: number | null;
  avg_response_ms: number | null;
  incidents_30d: number;
}