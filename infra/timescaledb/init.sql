-- infra/timescaledb/init.sql
CREATE EXTENSION IF NOT EXISTS timescaledb;

CREATE TABLE sensor_events (
    time        TIMESTAMPTZ      NOT NULL,
    id          TEXT,
    object_id   TEXT,
    type        TEXT,
    lat         DOUBLE PRECISION,
    lon         DOUBLE PRECISION,
    altitude    DOUBLE PRECISION,
    confidence  DOUBLE PRECISION,
    payload     JSONB
);
SELECT create_hypertable('sensor_events', 'time');

CREATE TABLE fused_tracks (
    time           TIMESTAMPTZ      NOT NULL,
    track_id       TEXT,
    object_id      TEXT,
    label          TEXT,
    fused_lat      DOUBLE PRECISION,
    fused_lon      DOUBLE PRECISION,
    fused_altitude DOUBLE PRECISION,
    heading        DOUBLE PRECISION,
    speed          DOUBLE PRECISION,
    confidence     DOUBLE PRECISION,
    classification TEXT,
    sources        TEXT[],
    kalman_state   JSONB
);
SELECT create_hypertable('fused_tracks', 'time');

CREATE TABLE alerts (
    time       TIMESTAMPTZ NOT NULL,
    id         TEXT,
    severity   TEXT,
    message    TEXT,
    track_id   TEXT
);
SELECT create_hypertable('alerts', 'time');

-- Useful indexes
CREATE INDEX idx_sensor_events_type ON sensor_events (type, time DESC);
CREATE INDEX idx_fused_tracks_id ON fused_tracks (track_id, time DESC);
CREATE INDEX idx_fused_tracks_object ON fused_tracks (object_id, time DESC);
CREATE INDEX idx_alerts_severity ON alerts (severity, time DESC);
