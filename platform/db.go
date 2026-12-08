package platform

import (
	"database/sql"
	"fmt"
	"io/fs"
	"strings"

	"fosyxinstaller/migrations"

	_ "modernc.org/sqlite"
)

// OpenDB opent een lokale SQLite-database. De DSN mag beginnen met sqlite:.
func OpenDB(dsn string) (*sql.DB, error) {
	dsn = strings.TrimPrefix(dsn, "sqlite:")
	if dsn == "" {
		return nil, fmt.Errorf("SQLite: databasepad ontbreekt")
	}

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("SQLite openen: %w", err)
	}

	// Eén verbinding bewaart ook bij :memory: dezelfde database.
	db.SetMaxOpenConns(1)
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("SQLite openen: %w", err)
	}
	return db, nil
}

// Migrate voert de ingebedde SQL-bestanden op bestandsnaamvolgorde uit.
// De wijzigingen en hun registratie worden samen vastgelegd.
func Migrate(db *sql.DB) error {
	names, err := fs.Glob(migrations.FS, "*.sql")
	if err != nil {
		return fmt.Errorf("migratiebestanden zoeken: %w", err)
	}

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("migratie starten: %w", err)
	}
	defer tx.Rollback()

	// Het register is nodig vóór de controle of 001_init.sql al is uitgevoerd.
	if _, err := tx.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			filename TEXT NOT NULL,
			tenant_id TEXT NOT NULL DEFAULT 'default',
			PRIMARY KEY (tenant_id, filename)
		)
	`); err != nil {
		return fmt.Errorf("migratieregister aanmaken: %w", err)
	}

	for _, name := range names {
		if err := applyMigration(tx, name); err != nil {
			return fmt.Errorf("migratie %s: %w", name, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("migraties vastleggen: %w", err)
	}
	return nil
}

func applyMigration(tx *sql.Tx, name string) error {
	// Registreer binnen de transactie. Bij een fout worden SQL en registratie teruggedraaid.
	result, err := tx.Exec(`
		INSERT INTO schema_migrations (filename)
		SELECT ?
		WHERE NOT EXISTS (
			SELECT 1 FROM schema_migrations WHERE tenant_id = 'default' AND filename = ?
		)
	`, name, name)
	if err != nil {
		return err
	}
	added, err := result.RowsAffected()
	if err != nil || added == 0 {
		return err
	}

	script, err := migrations.FS.ReadFile(name)
	if err != nil {
		return err
	}
	_, err = tx.Exec(string(script))
	return err
}
