CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- UNLOGGED: bypasses WAL writes for ~2-5x faster INSERT/COPY.
-- Trade-off: data is lost on crash, table is truncated on unclean shutdown.
-- Acceptable for a hot-log buffer that can be replayed from the source.
CREATE UNLOGGED TABLE logs (
    log_id    BIGSERIAL PRIMARY KEY,
    timestamp TIMESTAMPTZ NOT NULL,
    nf        VARCHAR(10) NOT NULL,
    api       VARCHAR(64) NOT NULL,
    imsi      VARCHAR(20) NOT NULL,
    latency   INTEGER NOT NULL,
    status    SMALLINT NOT NULL
);

-- Time-range queries are the most common access pattern; index supports them
-- without slowing writes meaningfully (the index is also WAL-skipped on UNLOGGED).
CREATE INDEX idx_logs_timestamp ON logs (timestamp);