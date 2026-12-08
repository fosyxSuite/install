package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstallDryRunLeavesSQLiteFileByteIdentical(t *testing.T) {
	path := writeInstallFile(t, "install.json", dryRunFile)
	env, dir := installEnv(t)
	if code, _, errs := exec(t, env, "status"); code != 0 {
		t.Fatalf("status: %d %q", code, errs)
	}
	db := filepath.Join(dir, "app.db")
	before, err := os.ReadFile(db)
	if err != nil {
		t.Fatal(err)
	}
	_, statusBefore, _ := exec(t, env, "status")
	if code, _, errs := exec(t, env, "--adapter", "fake", "install", "--dry-run", "--config", path); code != 0 {
		t.Fatalf("dry-run: %d %q", code, errs)
	}
	after, err := os.ReadFile(db)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Error("SQLite-bestand is veranderd door de dry-run")
	}
	if _, statusAfter, _ := exec(t, env, "status"); statusAfter != statusBefore {
		t.Errorf("status veranderd: %q -> %q", statusBefore, statusAfter)
	}
}

func TestInstallDryRunShowsNoSecretsAnywhere(t *testing.T) {
	const secret = "GEHEIM-xK9-token-4711"
	cases := map[string]string{
		"passwordref": `{"host":"pve.lan","dhcp":true,"name":"fosyx","admin":{"username":"b","password_ref":"` + secret + `"}}`,
		"extra":       `{"host":"pve.lan","dhcp":true,"name":"fosyx","token":"` + secret + `","password":"` + secret + `"}`,
		"kapot":       `{"host":"pve.lan","password":"` + secret,
	}
	for name, content := range cases {
		path := writeInstallFile(t, "install.json", content)
		for _, asJSON := range []bool{false, true} {
			env, _ := installEnv(t)
			env["APP_MASTER_KEY"] = strings.Repeat("ab", 32)
			args := []string{"--adapter", "fake"}
			if asJSON {
				args = append(args, "--json")
			}
			args = append(args, "install", "--dry-run", "--config", path, "--token-id", "tok")
			_, out, errs := exec(t, env, args...)
			if strings.Contains(out, secret) || strings.Contains(errs, secret) {
				t.Errorf("%s (json=%v): geheim lekt:\n%s\n%s", name, asJSON, out, errs)
			}
		}
	}
}
