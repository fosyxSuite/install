-- Tijd per installatiestap: wanneer de stap startte en klaar was (RFC3339, UTC; leeg = onbekend).
ALTER TABLE stappen ADD COLUMN gestart_op TEXT NOT NULL DEFAULT '';
ALTER TABLE stappen ADD COLUMN klaar_op TEXT NOT NULL DEFAULT '';
