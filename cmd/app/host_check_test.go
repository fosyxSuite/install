package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestHostCheckRegisteredGoodHostShowsTable(t *testing.T) {
	secretKeyEnv(t)
	dir := t.TempDir()
	if code, _, errs := addHost(t, dir, "pve1"); code != 0 {
		t.Fatalf("add: %d %q", code, errs)
	}
	code, out, errs := secretCLI(t, dir, "", "--adapter", "fake", "host", "check", "pve1")
	if code != 0 || errs != "" {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	for _, want := range []string{"CONTROLE", "UITKOMST", "TOELICHTING", "versie", "rechten", "opslag", "netwerk", "geslaagd"} {
		if !strings.Contains(out, want) {
			t.Errorf("mist %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out+errs+readSecretLog(t, dir), hostTestSecret) {
		t.Error("geheim lekt")
	}
}

func TestHostCheckMissingPrivilegesFailsWithAdvice(t *testing.T) {
	secretKeyEnv(t)
	dir := t.TempDir()
	addHost(t, dir, "pve1")
	code, out, errs := secretCLI(t, dir, "", "--adapter", "fake", "--scenario", "rechten-ontbreken", "host", "check", "pve1")
	if code != 1 {
		t.Fatalf("code %d", code)
	}
	if !strings.Contains(out, "mislukt") || !strings.Contains(out, "rechten") {
		t.Errorf("tabel: %s", out)
	}
	if !strings.Contains(errs, "Wat u kunt doen:") || !strings.Contains(errs, "rechten") {
		t.Errorf("stderr: %q", errs)
	}
	if strings.Contains(out+errs, hostTestSecret) {
		t.Error("geheim lekt")
	}
}

func TestHostCheckJSONListsChecksWithoutSecrets(t *testing.T) {
	secretKeyEnv(t)
	dir := t.TempDir()
	addHost(t, dir, "pve1")
	code, out, errs := secretCLI(t, dir, "", "--adapter", "fake", "--json", "host", "check", "pve1")
	var items []map[string]any
	if code != 0 || errs != "" || json.Unmarshal([]byte(out), &items) != nil || len(items) != 4 {
		t.Fatalf("code %d, %q, %q", code, out, errs)
	}
	if items[0]["name"] != "versie" || items[0]["outcome"] != "geslaagd" {
		t.Errorf("eerste controle: %v", items[0])
	}
	if strings.Contains(out, hostTestSecret) || strings.Contains(out, "root@pam") {
		t.Error("geheim in JSON")
	}
}

func TestHostCheckUnknownHostIsReadableError(t *testing.T) {
	secretKeyEnv(t)
	code, out, errs := secretCLI(t, t.TempDir(), "", "--adapter", "fake", "host", "check", "onbekend")
	if code != 1 || out != "" || !strings.Contains(errs, "bestaat niet") || !strings.Contains(errs, "onbekend") {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errs)
	}
}

func TestHelpMentionsHostCheckOfRegisteredHost(t *testing.T) {
	code, out, _ := secretCLI(t, t.TempDir(), "", "host", "check", "--help")
	if code != 0 || !strings.Contains(out, "app host check pve1") {
		t.Errorf("code %d:\n%s", code, out)
	}
}
