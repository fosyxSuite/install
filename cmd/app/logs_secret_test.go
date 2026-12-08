package main

import (
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

// seedLogs maakt de database via `app status` en zet daarna ongemaskeerde logregels rechtstreeks in SQLite.
func seedLogs(t *testing.T, env map[string]string, lines [][3]string) {
	t.Helper()
	if code, _, _ := exec(t, env, "status"); code != 0 {
		t.Fatalf("status: code %d", code)
	}
	db, err := sql.Open("sqlite", filepath.Join(env["DATA_DIR"], "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO installaties (id, state) VALUES (1, 'done')`); err != nil {
		t.Fatal(err)
	}
	for i, l := range lines {
		ts := "2026-12-08T10:00:0" + string(rune('0'+i)) + "Z"
		if _, err := db.Exec(`INSERT INTO logregels (installatie_id, tijdstip, niveau, stap, bericht) VALUES (1, ?, ?, ?, ?)`,
			ts, l[0], l[1], l[2]); err != nil {
			t.Fatal(err)
		}
	}
}

func TestLogsMasksSecretsAlreadyInDatabase(t *testing.T) {
	env, _ := installEnv(t)
	seedLogs(t, env, [][3]string{
		{"info", "create-container", "login met password=Geheim123! gelukt"},
		{"error", "database", "mislukt met Authorization: Bearer abcdef1234567890abcdef1234567890"},
	})
	code, text, errs := exec(t, env, "logs")
	if code != 0 || errs != "" {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	code, js, _ := exec(t, env, "logs", "--json")
	if code != 0 {
		t.Fatalf("json: code %d", code)
	}
	for _, s := range []string{text, js} {
		if strings.Contains(s, "Geheim123!") || strings.Contains(s, "abcdef1234567890") {
			t.Errorf("geheim in uitvoer:\n%s", s)
		}
	}
	var items []map[string]string
	if err := json.Unmarshal([]byte(js), &items); err != nil || len(items) != 2 {
		t.Fatalf("json %q: %v", js, err)
	}
	if items[0]["step"] != "create-container" || items[1]["step"] != "database" {
		t.Errorf("volgorde: %v", items)
	}
	if strings.Index(text, "create-container") > strings.Index(text, "database") {
		t.Errorf("tekst niet oudste eerst:\n%s", text)
	}
}

func TestLogsEmptyTableAndMissingDatabaseShowNoneFound(t *testing.T) {
	env, _ := installEnv(t)
	code, out, _ := exec(t, env, "logs", "--json")
	if code != 0 || strings.TrimSpace(out) != "[]" {
		t.Errorf("zonder database: code %d, %q", code, out)
	}
	seedLogs(t, env, nil)
	code, out, _ = exec(t, env, "logs")
	if code != 0 || strings.TrimSpace(out) != "Geen logboek gevonden." {
		t.Errorf("lege tabel: code %d, %q", code, out)
	}
	code, out, _ = exec(t, env, "logs", "--json")
	if code != 0 || strings.TrimSpace(out) != "[]" {
		t.Errorf("lege tabel json: code %d, %q", code, out)
	}
}

func TestLogsCorruptDatabaseIsReadableExit1(t *testing.T) {
	env, dir := installEnv(t)
	if err := os.WriteFile(filepath.Join(dir, "app.db"), []byte(strings.Repeat("kapot", 500)), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, errs := exec(t, env, "logs")
	if code != 1 || out != "" || strings.TrimSpace(errs) == "" || strings.Contains(errs, "goroutine") {
		t.Errorf("code %d, stdout %q, stderr %q", code, out, errs)
	}
}

func TestLogsUnknownFlagIsExit2(t *testing.T) {
	env, _ := installEnv(t)
	code, _, errs := exec(t, env, "logs", "--bestaatniet")
	if code != 2 || strings.TrimSpace(errs) == "" {
		t.Errorf("code %d, stderr %q", code, errs)
	}
}
