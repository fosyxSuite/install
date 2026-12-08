-- Het ene actieve installatieplan (JSON van de keuzes).
CREATE TABLE IF NOT EXISTS plan (
    tenant_id TEXT NOT NULL PRIMARY KEY DEFAULT 'default',
    keuzes TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
