package platform

import (
	"path/filepath"
	"testing"
)

func TestMigratePreservesExistingInstallations(t *testing.T) {
	db, err := OpenDB("sqlite:" + filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO installaties (id, tenant_id) VALUES (?, ?)", 42, "eigen-tenant"); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}

	var tenant string
	if err := db.QueryRow("SELECT tenant_id FROM installaties WHERE id = ?", 42).Scan(&tenant); err != nil {
		t.Fatal(err)
	}
	if tenant != "eigen-tenant" {
		t.Errorf("tenant_id = %q, verwacht eigen-tenant", tenant)
	}

	var registered int
	if err := db.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE filename = ? AND tenant_id = ?", "001_init.sql", "default").Scan(&registered); err != nil {
		t.Fatal(err)
	}
	if registered != 1 {
		t.Errorf("001_init.sql is %d keer geregistreerd, verwacht 1", registered)
	}
}

func TestMigrateCreatesTablesWithDefaultTenant(t *testing.T) {
	db, err := OpenDB(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		table  string
		insert string
	}{
		{"schema_migrations", "INSERT INTO schema_migrations (filename) VALUES ('voorbeeld.sql')"},
		{"hosts", "INSERT INTO hosts (naam, adres) VALUES ('proxmox', 'pve.local')"},
		{"installaties", "INSERT INTO installaties DEFAULT VALUES"},
		{"stappen", "INSERT INTO stappen (installatie_id, naam, status) VALUES (1, 'preflight', 'pending')"},
		{"gebeurtenissen", "INSERT INTO gebeurtenissen (installatie_id, bericht) VALUES (1, 'Gestart')"},
	} {
		t.Run(tc.table, func(t *testing.T) {
			if _, err := db.Exec(tc.insert); err != nil {
				t.Fatal(err)
			}
			var count, defaultCount int
			err := db.QueryRow("SELECT COUNT(*), COUNT(CASE WHEN tenant_id = 'default' THEN 1 END) FROM "+tc.table).
				Scan(&count, &defaultCount)
			if err != nil {
				t.Fatal(err)
			}
			if count == 0 || count != defaultCount {
				t.Errorf("%d van %d rijen hebben tenant_id 'default'", defaultCount, count)
			}
		})
	}
}
