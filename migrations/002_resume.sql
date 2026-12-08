-- Hervatbare installaties: de installer bewaart per installatie zijn config,
-- adapter en per stap of die klaar is en of de installer er iets voor aanmaakte.
ALTER TABLE installaties ADD COLUMN host TEXT NOT NULL DEFAULT '';
ALTER TABLE installaties ADD COLUMN vmid INTEGER NOT NULL DEFAULT 0;
ALTER TABLE installaties ADD COLUMN adapter TEXT NOT NULL DEFAULT '';
ALTER TABLE installaties ADD COLUMN config TEXT NOT NULL DEFAULT '';
ALTER TABLE installaties ADD COLUMN state TEXT NOT NULL DEFAULT '';

ALTER TABLE stappen ADD COLUMN done INTEGER NOT NULL DEFAULT 0;
ALTER TABLE stappen ADD COLUMN made INTEGER NOT NULL DEFAULT 0;
ALTER TABLE stappen ADD COLUMN vmid INTEGER NOT NULL DEFAULT 0;
ALTER TABLE stappen ADD COLUMN fout TEXT NOT NULL DEFAULT '';
