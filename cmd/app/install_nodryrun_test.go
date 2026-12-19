package main

import (
	"encoding/json"
	"strings"
	"testing"
)

const flatInstallFile = `{"host":"pve.lan","storage":"local-lvm","bridge":"vmbr0","dhcp":true,"gateway":"192.168.1.1","name":"fosyx","domain":"example.org","admin_user":"beheerder"}`

func TestInstallWithoutDryRunMissingFileSaysNotAvailable(t *testing.T) {
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "install", "--config", "bestaatniet.json")
	if code != 2 || out != "" || !strings.Contains(errs, "nog niet beschikbaar") {
		t.Errorf("code %d out %q err %q", code, out, errs)
	}
}

func TestInstallFlatFileRunsRealInstallWithFiveSteps(t *testing.T) {
	path := writeInstallFile(t, "install.json", flatInstallFile)
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "--json", "install", "--config", path, "--yes")
	if code != 0 || strings.Contains(errs, "nog niet beschikbaar") {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	var res struct {
		Steps []struct{ Name, Status string }
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("json: %v\n%s", err, out)
	}
	// Vijf stappen: create-container, start-container, database, core, register-host.
	if len(res.Steps) != 5 || res.Steps[0].Name != "create-container" ||
		res.Steps[1].Name != "start-container" || res.Steps[2].Name != "database" || res.Steps[3].Name != "core" ||
		res.Steps[4].Name != "register-host" {
		t.Fatalf("stappen: %+v", res.Steps)
	}
	code, st, _ := exec(t, env, "status")
	if code != 0 || stepText(st, "database") != "voltooid" || stepText(st, "core") != "voltooid" {
		t.Errorf("status code %d:\n%s", code, st)
	}
	if strings.Contains(strings.ToLower(st), "wachtwoord") || strings.Contains(strings.ToLower(st), "password") {
		t.Errorf("wachtwoord in status:\n%s", st)
	}
}

func TestInstallFlatFileDBMNeverReadyRollsBack(t *testing.T) {
	path := writeInstallFile(t, "install.json", flatInstallFile)
	env, _ := installEnv(t)
	env["APP_COREDB_TIMEOUT"] = "50ms"
	code, out, errs := exec(t, env, "--adapter", "fake", "--scenario", "dbm-nooit-klaar", "install", "--config", path, "--yes")
	if code != 1 {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errs)
	}
	all := out + errs
	if !strings.Contains(all, "database") || !strings.Contains(all, "time-out") {
		t.Errorf("uitvoer mist database/time-out:\n%s", all)
	}
	code, st, _ := exec(t, env, "status")
	if code != 0 {
		t.Fatalf("status code %d", code)
	}
	for _, name := range []string{"create-container", "start-container", "database"} {
		if got := stepText(st, name); got != "teruggedraaid" {
			t.Errorf("%s: %q\n%s", name, got, st)
		}
	}
}

func TestInstallUnreadableFormatStillSaysNotAvailable(t *testing.T) {
	path := writeInstallFile(t, "install.json", `niet json`)
	env, _ := installEnv(t)
	code, _, errs := exec(t, env, "--adapter", "fake", "install", "--config", path, "--yes")
	if code != 2 || !strings.Contains(errs, "nog niet beschikbaar") {
		t.Errorf("code %d err %q", code, errs)
	}
}
