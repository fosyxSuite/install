package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestInstallContainerStepCreatedThenSkippedOnRerun(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "install", "--config", path, "--yes")
	if code != 0 || !strings.Contains(out, "container aangemaakt en gestart") {
		t.Fatalf("eerste run: code %d, out %q, err %q", code, out, errs)
	}
	code, out, errs = exec(t, env, "--adapter", "fake", "install", "--config", path, "--yes")
	if code != 0 || !strings.Contains(out, "container bestaat al, overgeslagen") || strings.Contains(out, "aangemaakt en gestart") {
		t.Fatalf("tweede run: code %d, out %q, err %q", code, out, errs)
	}
}

func TestInstallContainerCreateFailureShowsCauseAndNextStep(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	scen := writeInstallFile(t, "scenario.json", `{"fail":{"create":"opslag zit vol"}}`)
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "--scenario", scen, "install", "--config", path, "--yes")
	if code != 1 || out != "" {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errs)
	}
	for _, want := range []string{"create-container", "opslag zit vol", "Wat nu:"} {
		if !strings.Contains(errs, want) {
			t.Errorf("mist %q in:\n%s", want, errs)
		}
	}
}

func TestInstallContainerJSONHasStapAndUitkomst(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	outcomes := func(args ...string) (int, []string) {
		code, out, errs := exec(t, env, args...)
		var res struct {
			Steps []struct{ Stap, Uitkomst string }
		}
		if err := json.Unmarshal([]byte(out), &res); err != nil {
			t.Fatalf("json: %v\n%s\n%s", err, out, errs)
		}
		var got []string
		for _, s := range res.Steps {
			got = append(got, s.Stap+"="+s.Uitkomst)
		}
		return code, got
	}
	code, got := outcomes("--adapter", "fake", "--json", "install", "--config", path, "--yes")
	if code != 0 || got[0] != "create-container=aangemaakt" {
		t.Errorf("eerste run: %d %v", code, got)
	}
	_, got = outcomes("--adapter", "fake", "--json", "install", "--config", path, "--yes")
	if got[0] != "create-container=overgeslagen" {
		t.Errorf("tweede run: %v", got)
	}
	scen := writeInstallFile(t, "scenario.json", `{"fail":{"create":"opslag zit vol"}}`)
	env, _ = installEnv(t)
	code, got = outcomes("--adapter", "fake", "--scenario", scen, "--json", "install", "--config", path, "--yes")
	if code != 1 || got[0] != "create-container=mislukt" {
		t.Errorf("faalrun: %d %v", code, got)
	}
}
