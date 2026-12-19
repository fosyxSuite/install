package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fosyxinstaller/features/adapters"
)

// Rechtgezet: '-h' is nu gelijk aan '--help' en toont de automatiseringshulp (story); de volledige scenariolijst staat in 'help'.
func TestGeneralHelpListsAllScenariosAndSecretExample(t *testing.T) {
	env, _ := installEnv(t)
	cases := []struct {
		lang string
		args []string
	}{{"", []string{"help"}}, {"en", []string{"help"}}}
	for _, c := range cases {
		e := map[string]string{"DATA_DIR": env["DATA_DIR"], "APP_LANG": c.lang}
		code, out, _ := exec(t, e, c.args...)
		if code != 0 {
			t.Fatalf("%v: code %d", c.args, code)
		}
		for _, name := range adapters.ScenarioNames() {
			if !strings.Contains(out, name) {
				t.Errorf("%v (%s): scenario %q ontbreekt", c.args, c.lang, name)
			}
		}
		if !strings.Contains(out, "--scenario geheim-in-fout") {
			t.Errorf("%v (%s): voorbeeldregel ontbreekt", c.args, c.lang)
		}
	}
}

func TestSecretScenarioFailsFromScenarioWithDataDirAndDSN(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, dir := installEnv(t)
	shared := filepath.Join(t.TempDir(), "other.db")
	env["DB_DSN"] = "sqlite:" + shared
	code, out, errs := exec(t, env, "--adapter", "fake", "--scenario", "geheim-in-fout", "install", "--config", path, "--yes")
	if code != 1 {
		t.Fatalf("code %d", code)
	}
	if strings.Contains(errs, "bestaat al met andere instellingen") || !strings.Contains(errs, `stap "database"`) {
		t.Errorf("fout komt niet uit het scenario:\n%s", errs)
	}
	if strings.Contains(out+errs, "Geheim123!") {
		t.Errorf("geheim in uitvoer")
	}
	for _, f := range []string{"app.db", "app.log"} {
		raw, err := os.ReadFile(filepath.Join(dir, f))
		if f == "app.db" && err != nil {
			t.Fatalf("app.db ontbreekt: %v", err)
		}
		if err == nil && strings.Contains(string(raw), "Geheim123!") {
			t.Errorf("geheim in %s", f)
		}
	}
	if _, err := os.Stat(shared); err == nil {
		t.Errorf("DB_DSN-database is aangemaakt")
	}
	code, js, errs := exec(t, env, "logs", "--json")
	var items []map[string]any
	if code != 0 || errs != "" || json.Unmarshal([]byte(js), &items) != nil {
		t.Fatalf("logs --json: code %d, %q, %q", code, js, errs)
	}
	if !strings.Contains(js, `"database"`) || !strings.Contains(js, "password=***") {
		t.Errorf("item voor stap database ontbreekt:\n%s", js)
	}
}

func TestLogsWithExtraArgumentIsUsageError(t *testing.T) {
	env, _ := installEnv(t)
	code, _, _ := exec(t, env, "logs", "extra")
	if code != 2 {
		t.Errorf("code %d, wil 2", code)
	}
}
