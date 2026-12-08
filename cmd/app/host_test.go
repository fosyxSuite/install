package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const hostTestSecret = "tok-host-9e4d7b21-geheim"

func hostTokenFile(t *testing.T, dir string) string {
	t.Helper()
	path := filepath.Join(dir, "t.txt")
	if err := os.WriteFile(path, []byte(hostTestSecret+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func addHost(t *testing.T, dir, name string) (int, string, string) {
	return secretCLI(t, dir, "", "host", "add", name, "--address", "10.0.0.5",
		"--token-id", "root@pam!fosyx", "--token-secret-file", hostTokenFile(t, dir))
}

func TestHostAddShowsNoSecret(t *testing.T) {
	secretKeyEnv(t)
	dir := t.TempDir()
	code, out, errs := addHost(t, dir, "pve1")
	if code != 0 || errs != "" || !strings.Contains(out, "host pve1 toegevoegd") {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errs)
	}
	if strings.Contains(out+errs+readSecretLog(t, dir), hostTestSecret) {
		t.Error("geheim lekt in uitvoer of logboek")
	}
}

func TestHostListTableAndJSON(t *testing.T) {
	secretKeyEnv(t)
	dir := t.TempDir()
	if code, _, errs := addHost(t, dir, "pve1"); code != 0 {
		t.Fatalf("add: %d %q", code, errs)
	}
	code, out, errs := secretCLI(t, dir, "", "host", "list")
	if code != 0 || errs != "" {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	for _, want := range []string{"NAAM", "ADRES", "AUTHENTICATIE", "STATUS", "pve1", "10.0.0.5", "token", "onbekend"} {
		if !strings.Contains(out, want) {
			t.Errorf("mist %q in:\n%s", want, out)
		}
	}
	code, out, errs = secretCLI(t, dir, "", "host", "list", "--json")
	var items []map[string]any
	if code != 0 || errs != "" || json.Unmarshal([]byte(out), &items) != nil || len(items) != 1 || items[0]["name"] != "pve1" {
		t.Fatalf("json: code %d, %q, %q", code, out, errs)
	}
	if strings.Contains(out, hostTestSecret) {
		t.Error("geheim in JSON")
	}
}

func TestHostSecondHostIsRefused(t *testing.T) {
	secretKeyEnv(t)
	dir := t.TempDir()
	if code, _, errs := addHost(t, dir, "pve1"); code != 0 {
		t.Fatalf("add: %d %q", code, errs)
	}
	code, out, errs := addHost(t, dir, "pve2")
	if code != 1 || out != "" || !strings.Contains(errs, "één host") {
		t.Errorf("code %d, stdout %q, stderr %q", code, out, errs)
	}
}

func TestHostRemoveDeletesHostAndSecrets(t *testing.T) {
	secretKeyEnv(t)
	dir := t.TempDir()
	if code, _, errs := addHost(t, dir, "pve1"); code != 0 {
		t.Fatalf("add: %d %q", code, errs)
	}
	code, out, errs := secretCLI(t, dir, "", "host", "remove", "pve1")
	if code != 0 || errs != "" || !strings.Contains(out, "host pve1 verwijderd") {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errs)
	}
	_, out, _ = secretCLI(t, dir, "", "host", "list")
	if !strings.Contains(out, "geen hosts") {
		t.Errorf("host staat er nog: %q", out)
	}
	_, out, _ = secretCLI(t, dir, "", "secret", "list", "--json")
	if strings.Contains(out, "host-pve1") {
		t.Errorf("geheim staat er nog: %q", out)
	}
	if code, _, errs := addHost(t, dir, "pve2"); code != 0 {
		t.Errorf("na verwijderen moet toevoegen weer kunnen: %d %q", code, errs)
	}
}

func TestHostDuplicateNameFailsWithoutLooseSecret(t *testing.T) {
	secretKeyEnv(t)
	dir := t.TempDir()
	if code, _, errs := addHost(t, dir, "pve1"); code != 0 {
		t.Fatalf("add: %d %q", code, errs)
	}
	code, _, errs := addHost(t, dir, "pve1")
	if code != 1 || !strings.Contains(errs, "bestaat al") {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	_, out, _ := secretCLI(t, dir, "", "secret", "list", "--json")
	if strings.Count(out, `"name"`) != 1 {
		t.Errorf("verwacht precies één geheim: %q", out)
	}
}

func TestHostAddSSHKeyFromStdin(t *testing.T) {
	secretKeyEnv(t)
	dir := t.TempDir()
	code, out, errs := secretCLI(t, dir, hostTestSecret+"\n", "host", "add", "pve1", "--address", "h", "--ssh-key", "-")
	if code != 0 || strings.Contains(out+errs+readSecretLog(t, dir), hostTestSecret) {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errs)
	}
	_, out, _ = secretCLI(t, dir, "", "host", "list")
	if !strings.Contains(out, "ssh") {
		t.Errorf("type ssh ontbreekt: %q", out)
	}
}

func TestHostAddUsageErrorHasExitCode2(t *testing.T) {
	secretKeyEnv(t)
	code, _, errs := secretCLI(t, t.TempDir(), "", "host", "add", "pve1")
	if code != 2 || errs == "" {
		t.Errorf("code %d, stderr %q", code, errs)
	}
}
