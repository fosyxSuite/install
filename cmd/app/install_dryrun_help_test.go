package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Rechtgezet: het voorbeeldbestand staat in features/cli/examples (zoals install_dryrun_docs_test.go); het pad ../../examples bestond niet.
const exampleDryRun = "../../features/cli/examples/install-dryrun.json"

func TestHelpDocumentsFakeTestModeVariables(t *testing.T) {
	for _, args := range [][]string{{"help"}, {"install", "--help"}} {
		env, _ := installEnv(t)
		code, out, _ := exec(t, env, args...)
		if code != 0 {
			t.Fatalf("%v: code %d", args, code)
		}
		for _, w := range []string{"APP_FAKE_MEMORY_MB", "APP_FAKE_CLOCKDIFF", "--adapter fake", "APP_FAKE_MEMORY_MB=2048 app"} {
			if !strings.Contains(out, w) {
				t.Errorf("%v mist %q", args, w)
			}
		}
	}
}

func TestExampleFileMemoryErrorTextAndJSON(t *testing.T) {
	for _, asJSON := range []bool{false, true} {
		env, _ := installEnv(t)
		t.Setenv("APP_FAKE_MEMORY_MB", "2048")
		args := []string{"--adapter", "fake"}
		if asJSON {
			args = append(args, "--json")
		}
		args = append(args, "install", "--dry-run", "--config", exampleDryRun)
		code, out, errs := exec(t, env, args...)
		if code != 1 || strings.TrimSpace(errs) == "" {
			t.Fatalf("json=%v code %d stderr %q", asJSON, code, errs)
		}
		if !strings.Contains(out, "geheugen") || !strings.Contains(out, "fout") {
			t.Errorf("json=%v mist geheugen/fout:\n%s", asJSON, out)
		}
		if !asJSON && !strings.Contains(out, "1. Container aanmaken") {
			t.Errorf("stappen ontbreken:\n%s", out)
		}
	}
}

func TestDryRunMissingAndInvalidFileExit2AndStdoutEmpty(t *testing.T) {
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "install", "--dry-run", "--config", "/bestaat/niet.json")
	if code != 2 || out != "" || !strings.Contains(errs, "/bestaat/niet.json") || !strings.Contains(errs, "kan niet worden gelezen") {
		t.Errorf("ontbrekend: %d %q %q", code, out, errs)
	}
	bad := filepath.Join(t.TempDir(), "kapot.json")
	if err := os.WriteFile(bad, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, errs = exec(t, env, "--adapter", "fake", "install", "--dry-run", "--config", bad)
	if code != 2 || out != "" || !strings.Contains(errs, "ongeldig") {
		t.Errorf("ongeldig: %d %q %q", code, out, errs)
	}
}

func TestDryRunNameFlagReplacesFileName(t *testing.T) {
	env, _ := installEnv(t)
	code, out, _ := exec(t, env, "--adapter", "fake", "install", "--dry-run", "--config", exampleDryRun)
	if code != 0 || !strings.Contains(out, "naam=fosyx-core") {
		t.Errorf("zonder --name: %d\n%s", code, out)
	}
	for _, asJSON := range []bool{false, true} {
		args := []string{"--adapter", "fake"}
		if asJSON {
			args = append(args, "--json")
		}
		args = append(args, "install", "--dry-run", "--config", exampleDryRun, "--name", "andere-naam")
		code, out, _ = exec(t, env, args...)
		if code != 0 || !strings.Contains(out, "andere-naam") || strings.Contains(out, "fosyx-core") {
			t.Errorf("json=%v: %d\n%s", asJSON, code, out)
		}
		if !asJSON && !strings.Contains(out, "naam=andere-naam") {
			t.Errorf("tekst mist naam=andere-naam:\n%s", out)
		}
	}
}
