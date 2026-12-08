package state

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// LogRepository bewaart logregels in tabel logregels (migrations/004_logboek.sql).
// platform.OpenDB zet MaxOpenConns op 1: sluit rows voor de volgende query.
type LogRepository struct {
	db  *sql.DB
	now func() time.Time
}

// NewLogRepository maakt een LogRepository op een gemigreerde database.
func NewLogRepository(db *sql.DB, now func() time.Time) *LogRepository {
	return &LogRepository{db: db, now: now}
}

// Append voegt één regel toe aan logregels.
//   - Step en Message gaan eerst door RedactLogMessage(…, secrets); er wordt nooit
//     iets ongemaskeerd opgeslagen.
//   - tijdstip = FormatTS(r.now().UTC()); line.At wordt genegeerd.
//   - Level leeg wordt LogInfo.
//   - Fouten worden verpakt met fmt.Errorf("logregel bewaren: %w", err).
func (r *LogRepository) Append(ctx context.Context, line LogLine, secrets []string) error {
	level := line.Level
	if level == "" {
		level = LogInfo
	}
	step := RedactLogMessage(line.Step, secrets)
	msg := RedactLogMessage(line.Message, secrets)
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO logregels (installatie_id, tijdstip, niveau, stap, bericht) VALUES (?, ?, ?, ?, ?)`,
		line.InstallID, FormatTS(r.now().UTC()), level, step, msg)
	if err != nil {
		return fmt.Errorf("logregel bewaren: %w", err)
	}
	return nil
}

// List geeft de regels van installatie installID op volgorde van id (oudste eerst),
// met At = ParseTS(tijdstip). Geen regels: lege (nil) slice en nil-fout.
// Fouten worden verpakt met fmt.Errorf("logboek lezen: %w", err).
func (r *LogRepository) List(ctx context.Context, installID int64) ([]LogLine, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, installatie_id, tijdstip, niveau, stap, bericht
		   FROM logregels
		  WHERE installatie_id = ?
		  ORDER BY id`, installID)
	if err != nil {
		return nil, fmt.Errorf("logboek lezen: %w", err)
	}
	defer rows.Close()

	var out []LogLine
	for rows.Next() {
		var l LogLine
		var at string
		if err := rows.Scan(&l.ID, &l.InstallID, &at, &l.Level, &l.Step, &l.Message); err != nil {
			return nil, fmt.Errorf("logboek lezen: %w", err)
		}
		l.At = ParseTS(at)
		out = append(out, l)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("logboek lezen: %w", err)
	}
	return out, nil
}
