package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSecretInErrorScenarioIsMaskedEverywhere(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, dir := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "--scenario", "geheim-in-fout", "install", "--config", path, "--yes")
	if code != 1 {
		t.Fatalf("install: code %d", code)
	}
	if strings.Contains(out+errs, "Geheim123!") {
		t.Errorf("geheim in installatie-uitvoer:\n%s\n%s", out, errs)
	}
	code, text, errs := exec(t, env, "logs")
	if code != 0 || errs != "" {
		t.Fatalf("logs: code %d, stderr %q", code, errs)
	}
	if strings.Contains(text, "Geheim123!") || !strings.Contains(text, "database") || !strings.Contains(text, "password=") {
		t.Errorf("logs niet gemaskeerd:\n%s", text)
	}
	code, js, _ := exec(t, env, "logs", "--json")
	var items []map[string]string
	if code != 0 || json.Unmarshal([]byte(js), &items) != nil || strings.Contains(js, "Geheim123!") {
		t.Errorf("json: code %d:\n%s", code, js)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "app.db"))
	if err == nil && strings.Contains(string(raw), "Geheim123!") {
		t.Errorf("geheim in app.db")
	}
}

func TestLogsInEmptyDirCreatesNoDatabase(t *testing.T) {
	env, dir := installEnv(t)
	code, out, errs := exec(t, env, "logs")
	if code != 0 || strings.TrimSpace(out) != "Geen logboek gevonden." || errs != "" {
		t.Errorf("code %d, %q, %q", code, out, errs)
	}
	if _, err := os.Stat(filepath.Join(dir, "app.db")); err == nil {
		t.Errorf("app.db is aangemaakt")
	}
}

// Rechtgezet: de volledige scenariolijst (adapters.ScenarioNames) staat in 'install --help', niet in de algemene 'help'; een onbekend scenario wordt gemeld door commando's die scenario's laden (zoals 'host check'), niet door 'status'.
func TestHelpListsSecretInErrorScenario(t *testing.T) {
	env, _ := installEnv(t)
	_, out, _ := exec(t, env, "install", "--help")
	if !strings.Contains(out, "geheim-in-fout") {
		t.Errorf("help mist scenario:\n%s", out)
	}
	_, _, errs := exec(t, env, "--adapter", "fake", "--scenario", "bestaat-niet", "host", "check", "demo")
	if !strings.Contains(errs, "geheim-in-fout") {
		t.Errorf("melding mist scenario:\n%s", errs)
	}
}
