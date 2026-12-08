package main

import (
	"bytes"
	"encoding/json"
	"os"
	osexec "os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// runApp voert de echte binary uit met een eigen datamap en geeft exitcode, stdout en stderr.
func runApp(t *testing.T, app, dataDir string, args ...string) (int, string, string) {
	t.Helper()
	cmd := osexec.Command(app, args...)
	cmd.Env = append(os.Environ(), "APP_LANG=", "APP_ADAPTER=", "APP_SCENARIO=", "FOSYX_PVE_TOKEN=", "DB_DSN=", "DATA_DIR="+dataDir)
	var so, se bytes.Buffer
	cmd.Stdout, cmd.Stderr = &so, &se
	_ = cmd.Run()
	return cmd.ProcessState.ExitCode(), so.String(), se.String()
}

func buildApp(t *testing.T) string {
	t.Helper()
	name := "app"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	app := filepath.Join(t.TempDir(), name)
	if out, err := osexec.Command(goTool(), "build", "-o", app, ".").CombinedOutput(); err != nil {
		t.Fatalf("app bouwen: %v\n%s", err, out)
	}
	return app
}

// Echte commando's in een lege datamap: database-faalt en daarna status (tekst en JSON).
func TestStatusProcessAfterDatabaseFailureScenario(t *testing.T) {
	app := buildApp(t)
	dir := t.TempDir()
	cfg := writeInstallFile(t, "install.json", installJSON)

	if code, out, errs := runApp(t, app, dir, "status"); code != 0 || out != "geen installaties\n" || errs != "" {
		t.Fatalf("leeg: %d %q %q", code, out, errs)
	}
	if code, out, errs := runApp(t, app, dir, "status", "--json"); code != 0 || out != "{\"installaties\":[]}\n" || errs != "" {
		t.Fatalf("leeg json: %d %q %q", code, out, errs)
	}
	code, _, errs := runApp(t, app, dir, "--adapter", "fake", "--scenario", "database-faalt", "install", "--config", cfg, "--yes")
	if code != 1 || !strings.Contains(errs, "database") {
		t.Fatalf("install: %d %q", code, errs)
	}
	code, out, errs := runApp(t, app, dir, "status")
	if code != 0 || errs != "" || !strings.HasPrefix(out, "1 installatie\n") {
		t.Fatalf("status: %d %q %q", code, out, errs)
	}
	for _, n := range []string{"create-container", "start-container"} {
		if got := stepText(out, n); got != "teruggedraaid" {
			t.Errorf("%s: %q\n%s", n, got, out)
		}
	}
	if got := stepText(out, "database"); got != "mislukt" {
		t.Errorf("database: %q", got)
	}
	for _, bad := range []string{"voltooid", "terugdraaien mislukt"} {
		if strings.Contains(out, bad) {
			t.Errorf("%q hoort niet voor te komen:\n%s", bad, out)
		}
	}
	_, js, _ := runApp(t, app, dir, "status", "--json")
	var got statusJSON
	if err := json.Unmarshal([]byte(js), &got); err != nil || len(got.Installaties) != 1 {
		t.Fatalf("json %q: %v", js, err)
	}
	for _, s := range got.Installaties[0].Stappen {
		want := map[string][2]string{
			"database":         {"failed", "mislukt"},
			"create-container": {"rolled_back", "teruggedraaid"},
			"start-container":  {"rolled_back", "teruggedraaid"},
		}[s.Naam]
		if want[0] != "" && (s.Status != want[0] || s.StatusTekst != want[1]) {
			t.Errorf("%s: %+v", s.Naam, s)
		}
	}
}

// terugdraaien-faalt: status blijft stabiel en toont rollback_failed.
func TestStatusProcessAfterRollbackFailureIsStable(t *testing.T) {
	app := buildApp(t)
	dir := t.TempDir()
	cfg := writeInstallFile(t, "install.json", installJSON)
	if code, _, _ := runApp(t, app, dir, "--adapter", "fake", "--scenario", "terugdraaien-faalt", "install", "--config", cfg, "--yes"); code != 1 {
		t.Fatalf("install: %d", code)
	}
	_, first, _ := runApp(t, app, dir, "status")
	_, second, _ := runApp(t, app, dir, "status")
	if first != second {
		t.Errorf("status wijzigt:\n%s\n%s", first, second)
	}
	if !strings.Contains(first, "terugdraaien mislukt") {
		t.Errorf("geen 'terugdraaien mislukt':\n%s", first)
	}
	_, js, _ := runApp(t, app, dir, "status", "--json")
	if !strings.Contains(js, `"rollback_failed"`) {
		t.Errorf("geen rollback_failed: %s", js)
	}
}
