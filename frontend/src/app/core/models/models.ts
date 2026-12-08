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