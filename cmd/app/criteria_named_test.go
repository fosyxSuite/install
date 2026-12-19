package main

import (
	"os"
	osexec "os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestHelpHasNoShowAdminPassword bouwt de binary en controleert dat --help de optie niet noemt.
func TestHelpHasNoShowAdminPassword(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "fosyx-installer")
	if out, err := osexec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	cmd := osexec.Command(bin, "--help")
	cmd.Env = append(os.Environ(), "DATA_DIR="+t.TempDir())
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("--help: %v\n%s", err, out)
	}
	if n := strings.Count(string(out), "show-admin-password"); n != 0 {
		t.Fatalf("%d keer show-admin-password in:\n%s", n, out)
	}
}

// TestShowAdminPasswordUnknownOption: install en wizard geven exitcode 2 en maken niets aan.
func TestShowAdminPasswordUnknownOption(t *testing.T) {
	TestShowAdminPasswordIsRejectedWithExit2AndChangesNothing(t)
	for _, cmd := range []string{"install", "wizard"} {
		env, dir := installEnv(t)
		code, out, _ := exec(t, env, "--adapter", "fake", cmd, "--show-admin-password")
		if code != 2 || out != "" {
			t.Errorf("%s: code %d, stdout %q", cmd, code, out)
		}
		if _, err := os.Stat(filepath.Join(dir, "app.db")); err == nil {
			t.Errorf("%s: database aangemaakt", cmd)
		}
	}
}

// TestInstallJSONNoSecrets: install --json bevat geen geheim en geen geheimveld.
func TestInstallJSONNoSecrets(t *testing.T) {
	TestInstallJSONHasNoSecretFieldsOrValues(t)
}
