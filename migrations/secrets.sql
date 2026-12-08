CREATE TABLE IF NOT EXISTS secrets (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    ciphertext BLOB NOT NULL CHECK (typeof(ciphertext) = 'blob'),
    created_at TEXT NOT NULL,
    tenant_id TEXT NOT NULL DEFAULT 'default' CHECK (tenant_id = 'default')
);
