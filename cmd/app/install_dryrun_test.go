package main

import (
	"encoding/json"
	"strings"
	"testing"
)

const dryRunFile = `{"host":"pve.lan","storage":"local-lvm","bridge":"vmbr0","dhcp":true,"name":"fosyx","domain":"example.org","admin_user":"beheerder"}`

func TestInstallDryRunShowsPreflightAndNumberedSteps(t *testing.T) {
	path := writeInstallFile(t, "install.json", dryRunFile)
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "install", "--dry-run", "--config", path)
	if code != 0 || errs != "" {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	for _, want := range []string{"cpu", "geheugen", "1. Container aanmaken", "5. Gezondheidscontrole", "ip=dhcp", "naam=fosyx", "domein=example.org", "gebruikersnaam=beheerder"} {
		if !strings.Contains(out, want) {
			t.Errorf("mist %q in:\n%s", want, out)
		}
	}
	if strings.Index(out, "cpu") > strings.Index(out, "1. Container") {
		t.Error("preflight hoort voor de stappen")
	}
}

func TestInstallDryRunJSONHasPreflightAndStappen(t *testing.T) {
	path := writeInstallFile(t, "install.json", dryRunFile)
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "--json", "install", "--dry-run", "--config", path)
	if code != 0 || errs != "" {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	var rep struct {
		Preflight []map[string]any `json:"preflight"`
		Stappen   []struct {
			Nummer       int               `json:"nummer"`
			Naam         string            `json:"naam"`
			Omschrijving string            `json:"omschrijving"`
			Parameters   map[string]string `json:"parameters"`
		} `json:"stappen"`
	}
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatalf("geen geldige JSON: %v\n%s", err, out)
	}
	if len(rep.Preflight) != 7 || len(rep.Stappen) != 5 || rep.Stappen[0].Nummer != 1 || rep.Stappen[0].Parameters["host"] != "pve.lan" {
		t.Errorf("rapport: %+v", rep)
	}
}

func TestInstallDryRunPreflightErrorIsShownWithExitCode1(t *testing.T) {
	path := writeInstallFile(t, "install.json", dryRunFile)
	env, _ := installEnv(t)
	t.Setenv("APP_FAKE_MEMORY_MB", "2048")
	code, out, errs := exec(t, env, "--adapter", "fake", "install", "--dry-run", "--config", path)
	if code != 1 || errs == "" {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	if !strings.Contains(out, "geheugen") || !strings.Contains(out, "fout") || !strings.Contains(out, "1. Container aanmaken") {
		t.Errorf("overzicht met fout verwacht:\n%s", out)
	}
}

func TestInstallDryRunMissingOrInvalidConfigIsReadableExit2(t *testing.T) {
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "install", "--dry-run", "--config", "/bestaat/niet.json")
	if code != 2 || out != "" || !strings.Contains(errs, "niet.json") || !strings.Contains(errs, "kan niet worden gelezen") {
		t.Errorf("ontbrekend: %d %q %q", code, out, errs)
	}
	bad := writeInstallFile(t, "kapot.json", "{")
	code, _, errs = exec(t, env, "--adapter", "fake", "install", "--dry-run", "--config", bad)
	if code != 2 || !strings.Contains(errs, "ongeldig") {
		t.Errorf("ongeldig: %d %q", code, errs)
	}
}

func TestInstallDryRunFlagWinsOverFile(t *testing.T) {
	path := writeInstallFile(t, "install.json", dryRunFile)
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "install", "--dry-run", "--config", path, "--name", "andere-naam", "--gateway", "10.0.0.1")
	if code != 0 || errs != "" {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	if !strings.Contains(out, "naam=andere-naam") || strings.Contains(out, "naam=fosyx") || !strings.Contains(out, "gateway=10.0.0.1") {
		t.Errorf("vlag moet winnen:\n%s", out)
	}
}

func TestInstallDryRunChangesNothing(t *testing.T) {
	path := writeInstallFile(t, "install.json", dryRunFile)
	env, _ := installEnv(t)
	if code, _, errs := exec(t, env, "--adapter", "fake", "install", "--dry-run", "--config", path); code != 0 {
		t.Fatalf("code %d %q", code, errs)
	}
	// Rechtgezet: lege status-JSON is {"installaties":[]} (zie TestStatusEmptyJSON); het bevat geen "0".
	code, out, _ := exec(t, env, "--json", "status")
	if code != 0 || strings.TrimSpace(out) != `{"installaties":[]}` {
		t.Errorf("status na dry-run: %d %q", code, out)
	}
}
