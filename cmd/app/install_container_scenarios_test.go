package main

import (
	"strings"
	"testing"
)

func TestInstallBuiltinContainerFailureScenarios(t *testing.T) {
	// De melding noemt de stap die faalde: create-container resp. start-container.
	cases := []struct{ scenario, step, cause string }{
		{"create-container-faalt", "create-container", "aanmaken van de container is mislukt"},
		{"start-container-faalt", "start-container", "starten van de container is mislukt"},
	}
	for _, c := range cases {
		path := writeInstallFile(t, "install.json", installJSON)
		env, dir := installEnv(t)
		code, out, errs := exec(t, env, "--adapter", "fake", "--scenario", c.scenario, "install", "--config", path, "--yes")
		if code != 1 || out != "" {
			t.Fatalf("%s: code %d, stdout %q, stderr %q", c.scenario, code, out, errs)
		}
		for _, want := range []string{c.step, c.cause, "; volgende stap: database"} {
			if !strings.Contains(errs, want) {
				t.Errorf("%s: mist %q in:\n%s", c.scenario, want, errs)
			}
		}
		if n := len(hostContainers(t, dir)); n != 0 {
			t.Errorf("%s: halve container in fake-host.json: %+v", c.scenario, hostContainers(t, dir))
		}
	}
}

func TestInstallFreshRunShowsAangemaaktAndContainerNameLastLine(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "install", "--config", path, "--yes")
	if code != 0 {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	if !strings.Contains(out, "container aanmaken: aangemaakt") || strings.Contains(out, "container aanmaken: uitgevoerd") {
		t.Errorf("create-container-status: %s", out)
	}
	if !strings.Contains(out, "Fosyx Core is geïnstalleerd in container fosyx.") || strings.Contains(out, "container 100") {
		t.Errorf("slotregel: %s", out)
	}
}
