-- Breidt de bestaande tabel hosts (001_init.sql: id, naam, adres, tenant_id) uit.
-- Geen CREATE TABLE: die tabel bestaat al.
ALTER TABLE hosts ADD COLUMN poort INTEGER NOT NULL DEFAULT 8006;
ALTER TABLE hosts ADD COLUMN auth_type TEXT NOT NULL DEFAULT 'token';
ALTER TABLE hosts ADD COLUMN token_id TEXT NOT NULL DEFAULT '';
ALTER TABLE hosts ADD COLUMN secret_name TEXT NOT NULL DEFAULT '';
ALTER TABLE hosts ADD COLUMN status TEXT NOT NULL DEFAULT 'onbekend';
CREATE UNIQUE INDEX IF NOT EXISTS hosts_naam_uniek ON hosts(naam);
