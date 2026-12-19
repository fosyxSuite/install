package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestInstallSuccessShowsDatabaseStepDoneWithFiveSteps(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "--json", "install", "--config", path, "--yes")
	if code != 0 {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	var res struct {
		Steps []struct{ Name, Status string }
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("json: %v\n%s", err, out)
	}
	// Vijf stappen: create-container, start-container, database, core, register-host.
	if len(res.Steps) != 5 || res.Steps[2].Name != "database" || res.Steps[3].Name != "core" || res.Steps[4].Name != "register-host" {
		t.Fatalf("stappen: %+v", res.Steps)
	}
	if s := res.Steps[2].Status; s != "done" && s != "already_done" {
		t.Errorf("databasestatus %q", s)
	}
}

func TestStatusShowsDatabaseStepWithoutPassword(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	if code, _, errs := exec(t, env, "--adapter", "fake", "install", "--config", path, "--yes"); code != 0 {
		t.Fatalf("install: code %d, %q", code, errs)
	}
	code, out, _ := exec(t, env, "status")
	if code != 0 {
		t.Fatalf("status: code %d", code)
	}
	if got := stepText(out, "database"); got != "voltooid" {
		t.Errorf("database: %q\n%s", got, out)
	}
	if got := stepText(out, "core"); got != "voltooid" {
		t.Errorf("core: %q\n%s", got, out)
	}
	lower := strings.ToLower(out)
	for _, banned := range []string{"password", "wachtwoord", "db-password"} {
		if strings.Contains(lower, banned) {
			t.Errorf("status bevat %q:\n%s", banned, out)
		}
	}
}

func TestInstallDBMNeverReadyTimesOutWithReadableErrorExit1(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	env["APP_COREDB_TIMEOUT"] = "50ms"
	code, out, errs := exec(t, env, "--scenario", "dbm-nooit-klaar", "install", "--config", path, "--yes")
	if code != 1 || out != "" {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errs)
	}
	if !strings.Contains(errs, "database") || strings.Contains(errs, "goroutine") {
		t.Errorf("onleesbare melding:\n%s", errs)
	}
}

func TestInstallDBMInstallFailedExit1(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	code, _, errs := exec(t, env, "--scenario", "dbm-installatie-mislukt", "install", "--config", path, "--yes")
	if code != 1 || !strings.Contains(errs, "database") {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
}
