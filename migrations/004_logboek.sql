-- Logboek per installatie: elke regel is al gemaskeerd voordat hij hier komt.
CREATE TABLE IF NOT EXISTS logregels (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    installatie_id INTEGER NOT NULL,
    tijdstip       TEXT    NOT NULL,
    niveau         TEXT    NOT NULL,
    stap           TEXT    NOT NULL,
    bericht        TEXT    NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_logregels_installatie ON logregels (installatie_id, id);
