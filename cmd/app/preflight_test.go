package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func preflightSetup(t *testing.T) string {
	t.Helper()
	secretKeyEnv(t)
	dir := t.TempDir()
	if code, _, errs := addHost(t, dir, "pve1"); code != 0 {
		t.Fatalf("add: %d %q", code, errs)
	}
	return dir
}

func TestPreflightGoodHostShowsSevenOKChecks(t *testing.T) {
	dir := preflightSetup(t)
	code, out, errs := secretCLI(t, dir, "", "--adapter", "fake", "preflight", "--host", "pve1")
	if code != 0 || errs != "" {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	for _, want := range []string{"CONTROLE", "UITKOMST", "TOELICHTING", "cpu", "geheugen", "schijf", "netwerk", "klok", "dns", "internet"} {
		if !strings.Contains(out, want) {
			t.Errorf("mist %q in:\n%s", want, out)
		}
	}
	if n := strings.Count(out, " ok "); n != 7 {
		t.Errorf("%d keer ok, verwacht 7:\n%s", n, out)
	}
	if strings.Contains(out+errs+readSecretLog(t, dir), hostTestSecret) {
		t.Error("geheim lekt")
	}
}

func TestPreflightLowMemoryFailsWithNeededAndPresent(t *testing.T) {
	dir := preflightSetup(t)
	t.Setenv("APP_FAKE_MEMORY_MB", "2048")
	code, out, errs := secretCLI(t, dir, "", "--adapter", "fake", "preflight", "--host", "pve1")
	if code != 1 {
		t.Fatalf("code %d", code)
	}
	if !strings.Contains(out, "fout") || !strings.Contains(out, "nodig: 4096 MB, aanwezig: 2048 MB") {
		t.Errorf("tabel:\n%s", out)
	}
	if errs == "" || strings.Contains(out+errs, hostTestSecret) {
		t.Errorf("stderr %q", errs)
	}
}

func TestPreflightClockSkewIsWarningWithAdviceExitZero(t *testing.T) {
	dir := preflightSetup(t)
	t.Setenv("APP_FAKE_CLOCK_SKEW_SEC", "120")
	code, out, errs := secretCLI(t, dir, "", "--adapter", "fake", "preflight", "--host", "pve1")
	if code != 0 || errs != "" {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	if !strings.Contains(out, "waarschuwing") || !strings.Contains(out, "NTP") {
		t.Errorf("tabel:\n%s", out)
	}
}

func TestPreflightJSONHasNameOutcomeAndNote(t *testing.T) {
	dir := preflightSetup(t)
	code, out, errs := secretCLI(t, dir, "", "--adapter", "fake", "--json", "preflight", "--host", "pve1")
	var items []map[string]string
	if code != 0 || errs != "" || json.Unmarshal([]byte(out), &items) != nil || len(items) != 7 {
		t.Fatalf("code %d, %q, %q", code, out, errs)
	}
	for _, it := range items {
		if it["naam"] == "" || it["uitkomst"] != "ok" || it["toelichting"] == "" {
			t.Errorf("item: %v", it)
		}
	}
	if strings.Contains(out, hostTestSecret) {
		t.Error("geheim in JSON")
	}
}

func TestPreflightUnknownHostIsReadableError(t *testing.T) {
	secretKeyEnv(t)
	code, out, errs := secretCLI(t, t.TempDir(), "", "--adapter", "fake", "preflight", "--host", "onbekend")
	if code != 1 || out != "" || !strings.Contains(errs, "bestaat niet") || !strings.Contains(errs, "onbekend") {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errs)
	}
}

func TestPreflightWithoutHostIsUsageError(t *testing.T) {
	secretKeyEnv(t)
	code, _, errs := secretCLI(t, t.TempDir(), "", "--adapter", "fake", "preflight")
	if code != 2 || errs == "" {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
}

func TestHelpListsPreflight(t *testing.T) {
	code, out, _ := secretCLI(t, t.TempDir(), "", "help")
	if code != 0 || !strings.Contains(out, "preflight") {
		t.Errorf("code %d:\n%s", code, out)
	}
}
