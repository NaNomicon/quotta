package sqlite

const schema = `
CREATE TABLE IF NOT EXISTS poll_runs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS provider_snapshots (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    poll_run_id INTEGER NOT NULL,
    provider_id TEXT NOT NULL,
    collected_at TEXT NOT NULL,
    FOREIGN KEY (poll_run_id) REFERENCES poll_runs(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS quota_entries (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    provider_snapshot_id INTEGER NOT NULL,
    name TEXT NOT NULL,
    used INTEGER NOT NULL,
    quota_limit INTEGER NOT NULL,
    reset_at TEXT NOT NULL,
    FOREIGN KEY (provider_snapshot_id) REFERENCES provider_snapshots(id) ON DELETE CASCADE
);
`
