CREATE EXTENSION IF NOT EXISTS citext;

CREATE TABLE users (
    id            BIGSERIAL PRIMARY KEY,
    email         CITEXT       NOT NULL UNIQUE,
    password_hash TEXT         NOT NULL,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE TABLE monitors (
    id              BIGSERIAL PRIMARY KEY,
    user_id         BIGINT       NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name            VARCHAR(100) NOT NULL,
    url             TEXT         NOT NULL,
    interval_sec    INT          NOT NULL DEFAULT 60  CHECK (interval_sec BETWEEN 30 AND 3600),
    timeout_sec     INT          NOT NULL DEFAULT 10  CHECK (timeout_sec BETWEEN 1 AND 30),
    expected_status INT          NOT NULL DEFAULT 200 CHECK (expected_status BETWEEN 100 AND 599),
    is_active       BOOLEAN      NOT NULL DEFAULT true,
    last_is_up      BOOLEAN,
    next_check_at   TIMESTAMPTZ  NOT NULL DEFAULT now(),
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT monitors_url_http CHECK (url ~* '^https?://')
);

CREATE TABLE checks (
    id          BIGSERIAL PRIMARY KEY,
    monitor_id  BIGINT      NOT NULL REFERENCES monitors(id) ON DELETE CASCADE,
    checked_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    status_code INT,
    response_ms INT,
    is_up       BOOLEAN     NOT NULL,
    error       TEXT
);

CREATE TABLE incidents (
    id          BIGSERIAL PRIMARY KEY,
    monitor_id  BIGINT      NOT NULL REFERENCES monitors(id) ON DELETE CASCADE,
    started_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    resolved_at TIMESTAMPTZ,
    reason      TEXT,
    CONSTRAINT incidents_time_order CHECK (resolved_at IS NULL OR resolved_at >= started_at)
);