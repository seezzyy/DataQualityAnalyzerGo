CREATE TABLE reports (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    filename TEXT NOT NULL,
    rows BIGINT NOT NULL CHECK (rows >= 0),
    columns BIGINT NOT NULL CHECK (columns >= 0),
    missing JSONB NOT NULL,
    duplicates BIGINT NOT NULL CHECK (duplicates >= 0),
    outliers JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_reports_created_at
    ON reports (created_at DESC);