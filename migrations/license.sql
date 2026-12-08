-- Opgeslagen Enterprise-licentiesleutel (één rij per tenant).
CREATE TABLE IF NOT EXISTS license (
    tenant_id TEXT NOT NULL PRIMARY KEY DEFAULT 'default',
    license_key TEXT NOT NULL,
    created_at TEXT NOT NULL
);
