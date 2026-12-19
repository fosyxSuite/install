package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestNonInteractiveJSONSuccessIsOneResultWithStatusAndURL(t *testing.T) {
	t.Setenv("FOSYX_ADMIN_PASSWORD", "pw-niet-interactief-1")
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "--json", "install", "--config", path, "--yes")
	if code != 0 || errs != "" {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("geen één JSON-resultaat: %v\n%s", err, out)
	}
	// Rechtgezet: de story laat het slotoverzicht de URL op het IPv4-adres van de Core-container tonen (nepadres 192.168.100.10).
	if got["status"] != "ok" || got["url"] != "https://192.168.100.10/" || got["fout"] != nil {
		t.Errorf("onverwacht resultaat: %v", got)
	}
}

func TestNonInteractiveFlagActsLikeYes(t *testing.T) {
	t.Setenv("FOSYX_ADMIN_PASSWORD", "pw-niet-interactief-2")
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	code, _, errs := exec(t, env, "--adapter", "fake", "install", "--config", path, "--non-interactive")
	if code != 0 {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
}

func TestInstallWithoutConfigNamesRequiredFlagsExit2(t *testing.T) {
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "install", "--non-interactive")
	if code != 2 || out != "" || !strings.Contains(errs, "--config") || !strings.Contains(errs, "--yes") {
		t.Errorf("code %d, stdout %q, stderr %q", code, out, errs)
	}
}

func TestNonInteractiveJSONFailureHasCodeAndNextStepExit1(t *testing.T) {
	t.Setenv("FOSYX_ADMIN_PASSWORD", "pw-niet-interactief-3")
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	code, out, _ := exec(t, env, "--adapter", "fake", "--scenario", "database-faalt", "--json", "install", "--config", path, "--yes")
	if code != 1 {
		t.Fatalf("code %d", code)
	}
	var got struct {
		Status string `json:"status"`
		URL    string `json:"url"`
		Fout   struct {
			Code         string `json:"code"`
			VolgendeStap string `json:"volgende_stap"`
		} `json:"fout"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("geen JSON: %v\n%s", err, out)
	}
	if got.Status != "failed" || got.URL != "" || got.Fout.Code != "step_database_failed" || got.Fout.VolgendeStap == "" {
		t.Errorf("onvolledig foutresultaat: %+v", got)
	}
}
