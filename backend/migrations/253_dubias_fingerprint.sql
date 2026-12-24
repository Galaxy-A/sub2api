CREATE TABLE IF NOT EXISTS dubias_fingerprint_states (
    id BIGSERIAL PRIMARY KEY,
    target_type VARCHAR(32) NOT NULL,
    target_id BIGINT NOT NULL,
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    interval_seconds INT NOT NULL DEFAULT 43200,
    options_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    tested_model VARCHAR(200) NOT NULL DEFAULT '',
    top_model VARCHAR(200) NOT NULL DEFAULT '',
    top_display_name VARCHAR(200) NOT NULL DEFAULT '',
    outcome VARCHAR(32) NOT NULL DEFAULT '',
    probability DOUBLE PRECISION NULL,
    ranking_score DOUBLE PRECISION NULL,
    used_outputs INT NOT NULL DEFAULT 0,
    detector_version VARCHAR(128) NOT NULL DEFAULT '',
    tokenizer_verdict JSONB NULL,
    result_json JSONB NULL,
    error_message TEXT NOT NULL DEFAULT '',
    alert_active BOOLEAN NOT NULL DEFAULT FALSE,
    alert_acknowledged BOOLEAN NOT NULL DEFAULT FALSE,
    last_checked_at TIMESTAMPTZ NULL,
    last_telemetry_at TIMESTAMPTZ NULL,
    last_telemetry_key VARCHAR(255) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_dubias_fingerprint_target UNIQUE (target_type, target_id)
);

CREATE INDEX IF NOT EXISTS idx_dubias_fp_monitor_sched
    ON dubias_fingerprint_states (target_type, enabled, last_checked_at);

CREATE INDEX IF NOT EXISTS idx_dubias_fp_alert
    ON dubias_fingerprint_states (target_type, alert_active)
    WHERE alert_active = TRUE;
