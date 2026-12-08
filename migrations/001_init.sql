CREATE TABLE IF NOT EXISTS schema_migrations (
    filename TEXT NOT NULL,
    tenant_id TEXT NOT NULL DEFAULT 'default',
    PRIMARY KEY (tenant_id, filename)
);

CREATE TABLE IF NOT EXISTS hosts (
    id INTEGER NOT NULL PRIMARY KEY,
    naam TEXT NOT NULL,
    adres TEXT NOT NULL,
    tenant_id TEXT NOT NULL DEFAULT 'default'
);

CREATE TABLE IF NOT EXISTS installaties (
    id INTEGER NOT NULL PRIMARY KEY,
    host_id INTEGER,
    tenant_id TEXT NOT NULL DEFAULT 'default'
);

CREATE TABLE IF NOT EXISTS stappen (
    id INTEGER NOT NULL PRIMARY KEY,
    installatie_id INTEGER NOT NULL,
    naam TEXT NOT NULL,
    status TEXT NOT NULL,
    tenant_id TEXT NOT NULL DEFAULT 'default'
);

CREATE TABLE IF NOT EXISTS gebeurtenissen (
    id INTEGER NOT NULL PRIMARY KEY,
    installatie_id INTEGER NOT NULL,
    bericht TEXT NOT NULL,
    tenant_id TEXT NOT NULL DEFAULT 'default'
);
