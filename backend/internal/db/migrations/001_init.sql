CREATE TABLE IF NOT EXISTS slates (
    path        TEXT PRIMARY KEY,
    content     TEXT NOT NULL DEFAULT '',
    version     INTEGER NOT NULL DEFAULT 0,
    locked      BOOLEAN NOT NULL DEFAULT FALSE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS reports (
    id           SERIAL PRIMARY KEY,
    path         TEXT NOT NULL,
    category     TEXT NOT NULL,
    context      TEXT,
    reporter_ip  TEXT NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS reports_path_idx ON reports (path);
CREATE INDEX IF NOT EXISTS reports_created_at_idx ON reports (created_at);
