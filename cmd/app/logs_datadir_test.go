package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstallAndLogsUseDataDirEvenWithDBDSN(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, dir := installEnv(t)
	shared := filepath.Join(t.TempDir(), "shared.db")
	env["DB_DSN"] = "sqlite:" + shared
	code, _, _ := exec(t, env, "--adapter", "fake", "--scenario", "geheim-in-fout", "install", "--config", path, "--yes")
	if code != 1 {
		t.Fatalf("install: code %d", code)
	}
	if _, err := os.Stat(filepath.Join(dir, "app.db")); err != nil {
		t.Fatalf("app.db ontbreekt in DATA_DIR: %v", err)
	}
	if _, err := os.Stat(shared); err == nil {
		t.Errorf("gedeelde DB_DSN-database is gebruikt")
	}
	code, out, errs := exec(t, env, "logs")
	if code != 0 || errs != "" || !strings.Contains(out, "password=***") || strings.Contains(out, "Geheim123!") {
		t.Errorf("logs: code %d, %q, %q", code, out, errs)
	}
}
