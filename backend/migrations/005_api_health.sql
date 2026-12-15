-- Scheduled health checks for the super admin API panel. Additive only.
CREATE TABLE IF NOT EXISTS api_health_checks (
    id          BIGINT AUTO_INCREMENT PRIMARY KEY,
    checked_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    endpoint    VARCHAR(255) NOT NULL,
    status_code INTEGER NOT NULL,
    ok          TINYINT(1) NOT NULL,
    problem     MEDIUMTEXT NOT NULL DEFAULT (''),
    solution    MEDIUMTEXT NOT NULL DEFAULT (''),
    detail      MEDIUMTEXT NOT NULL DEFAULT (''),
    latency_ms  INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX api_health_checked_idx ON api_health_checks(checked_at DESC);
