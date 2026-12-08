package main

import (
	"encoding/json"
	"strings"
	"testing"
)

const dryRunStaticFile = `{"host":"file-host","storage":"file-storage","bridge":"file-bridge","ip":"192.168.1.50/24","gateway":"192.168.1.1","name":"fosyx-core","domain":"file.example","admin_user":"beheerder"}`

func TestInstallDryRunJSONShowsPreflightErrorWithExitCode1(t *testing.T) {
	path := writeInstallFile(t, "install.json", dryRunFile)
	env, _ := installEnv(t)
	t.Setenv("APP_FAKE_MEMORY_MB", "2048")
	code, out, errs := exec(t, env, "--adapter", "fake", "--json", "install", "--dry-run", "--config", path)
	if code != 1 || errs == "" {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	var rep struct {
		Preflight []map[string]any `json:"preflight"`
		Stappen   []map[string]any `json:"stappen"`
	}
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatalf("geen geldige JSON: %v\n%s", err, out)
	}
	if len(rep.Stappen) != 5 || !strings.Contains(out, `"fout"`) || !strings.Contains(out, "geheugen") {
		t.Errorf("overzicht met fout verwacht:\n%s", out)
	}
}

func TestInstallDryRunEveryFlagWinsOverFileInTextAndJSON(t *testing.T) {
	path := writeInstallFile(t, "install.json", dryRunStaticFile)
	flags := []string{
		"--host", "vlag-host", "--storage", "vlag-storage", "--bridge", "vlag-bridge",
		"--ip", "10.1.1.5/24", "--gateway", "10.1.1.1", "--name", "test-core", "--domain", "vlag.example",
	}
	wants := []string{"vlag-host", "vlag-storage", "vlag-bridge", "10.1.1.5/24", "10.1.1.1", "test-core", "vlag.example"}
	gone := []string{"file-host", "file-storage", "file-bridge", "192.168.1.50", "192.168.1.1", "fosyx-core", "file.example"}
	for _, asJSON := range []bool{false, true} {
		env, _ := installEnv(t)
		args := []string{"--adapter", "fake"}
		if asJSON {
			args = append(args, "--json")
		}
		args = append(args, "install", "--dry-run", "--config", path)
		args = append(args, flags...)
		code, out, errs := exec(t, env, args...)
		if code != 0 || errs != "" {
			t.Fatalf("json=%v code %d, stderr %q\n%s", asJSON, code, errs, out)
		}
		for _, w := range wants {
			if !strings.Contains(out, w) {
				t.Errorf("json=%v mist %q in:\n%s", asJSON, w, out)
			}
		}
		for _, g := range gone {
			if strings.Contains(out, g) {
				t.Errorf("json=%v bevat nog bestandswaarde %q in:\n%s", asJSON, g, out)
			}
		}
	}
}

func TestInstallDryRunWithoutConfigIsReadableExit2(t *testing.T) {
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "install", "--dry-run")
	if code != 2 || out != "" || strings.TrimSpace(errs) == "" {
		t.Errorf("zonder --config: %d %q %q", code, out, errs)
	}
}
