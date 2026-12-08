-- Bevestigde SSH-hostsleutels (vingerafdruk SHA256) per hostnaam.
CREATE TABLE IF NOT EXISTS host_keys (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id TEXT NOT NULL DEFAULT 'default',
    name TEXT NOT NULL,
    fingerprint TEXT NOT NULL,
    created_at TEXT NOT NULL,
    UNIQUE (tenant_id, name)
);
