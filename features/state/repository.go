package state

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// Repository bewaart installaties in de lokale SQLite-database (tabellen
// installaties en stappen, zie migrations/002_resume.sql en 003_tijd.sql). Let op: platform.OpenDB
// zet MaxOpenConns op 1: gebruik binnen een transactie alleen de tx (nooit r.db),
// en sluit rows voordat je de volgende query doet.
type Repository struct{ db *sql.DB }

// NewRepository maakt een Repository op een gemigreerde database.
func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

// Latest geeft de laatst bewaarde installatie: de rij met het hoogste id in
// installaties waarvan state <> ” (oudere rijen zonder state tellen niet mee),
// met zijn stappen (installatie_id = id) gesorteerd op id. Geen rij:
// (InstallRun{}, false, nil).
func (r *Repository) Latest(ctx context.Context) (InstallRun, bool, error) {
	var run InstallRun
	err := r.db.QueryRowContext(ctx,
		`SELECT id, host, vmid, adapter, config, state
		   FROM installaties
		  WHERE state <> ''
		  ORDER BY id DESC
		  LIMIT 1`).Scan(&run.ID, &run.Host, &run.VMID, &run.Adapter, &run.Config, &run.State)
	if errors.Is(err, sql.ErrNoRows) {
		return InstallRun{}, false, nil
	}
	if err != nil {
		return InstallRun{}, false, fmt.Errorf("laatste installatie lezen: %w", err)
	}
	steps, err := r.loadSteps(ctx, run.ID)
	if err != nil {
		return InstallRun{}, false, err
	}
	run.Steps = steps
	return run, true, nil
}

// loadSteps leest de stappen van één installatie op volgorde van id en sluit
// de rows voordat het terugkeert. Started/Finished komen uit gestart_op/klaar_op (ParseTS).
func (r *Repository) loadSteps(ctx context.Context, id int64) ([]StepRow, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT naam, status, done, made, vmid, fout, gestart_op, klaar_op
		   FROM stappen
		  WHERE installatie_id = ?
		  ORDER BY id`, id)
	if err != nil {
		return nil, fmt.Errorf("stappen lezen: %w", err)
	}
	defer rows.Close()

	var steps []StepRow
	for rows.Next() {
		var s StepRow
		var done, made int
		var started, finished string
		if err := rows.Scan(&s.Name, &s.Status, &done, &made, &s.VMID, &s.Error, &started, &finished); err != nil {
			return nil, fmt.Errorf("stap lezen: %w", err)
		}
		s.Done, s.Made = done != 0, made != 0
		s.Started, s.Finished = ParseTS(started), ParseTS(finished)
		steps = append(steps, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("stappen lezen: %w", err)
	}
	return steps, nil
}

// Save bewaart run in één transactie en geeft het id terug. ID 0 = INSERT,
// ID > 0 = UPDATE (onbekend id geeft een fout). Daarna worden de stappen
// vervangen; de kolom status krijgt StepStatus(stap).
func (r *Repository) Save(ctx context.Context, run InstallRun) (int64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("installatie bewaren starten: %w", err)
	}
	defer tx.Rollback()

	id, err := saveRun(ctx, tx, run)
	if err != nil {
		return 0, err
	}
	if err := replaceSteps(ctx, tx, id, run.Steps); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("installatie vastleggen: %w", err)
	}
	return id, nil
}

// saveRun voegt de installatie toe (ID 0) of werkt haar bij en geeft het id.
func saveRun(ctx context.Context, tx *sql.Tx, run InstallRun) (int64, error) {
	if run.ID == 0 {
		res, err := tx.ExecContext(ctx,
			`INSERT INTO installaties (host, vmid, adapter, config, state)
			 VALUES (?, ?, ?, ?, ?)`,
			run.Host, run.VMID, run.Adapter, run.Config, run.State)
		if err != nil {
			return 0, fmt.Errorf("installatie toevoegen: %w", err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			return 0, fmt.Errorf("installatie-id bepalen: %w", err)
		}
		return id, nil
	}
	res, err := tx.ExecContext(ctx,
		`UPDATE installaties
		    SET host = ?, vmid = ?, adapter = ?, config = ?, state = ?
		  WHERE id = ?`,
		run.Host, run.VMID, run.Adapter, run.Config, run.State, run.ID)
	if err != nil {
		return 0, fmt.Errorf("installatie bijwerken: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("installatie bijwerken: %w", err)
	}
	if n == 0 {
		return 0, fmt.Errorf("installatie %d bestaat niet", run.ID)
	}
	return run.ID, nil
}

// replaceSteps verwijdert de stappen van installatie id en voegt steps in
// (inclusief gestart_op = FormatTS(Started) en klaar_op = FormatTS(Finished)).
func replaceSteps(ctx context.Context, tx *sql.Tx, id int64, steps []StepRow) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM stappen WHERE installatie_id = ?`, id); err != nil {
		return fmt.Errorf("oude stappen verwijderen: %w", err)
	}
	for _, s := range steps {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO stappen (installatie_id, naam, status, done, made, vmid, fout, gestart_op, klaar_op)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			id, s.Name, StepStatus(s), boolInt(s.Done), boolInt(s.Made), s.VMID, s.Error,
			FormatTS(s.Started), FormatTS(s.Finished))
		if err != nil {
			return fmt.Errorf("stap %s bewaren: %w", s.Name, err)
		}
	}
	return nil
}

// boolInt geeft 1 voor true en 0 voor false.
func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
