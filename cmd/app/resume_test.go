package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Een installatie heeft vijf stappen (create-container, start-container, database, core, register-host); verwachtingen over aantallen "uitgevoerd" (3) en JSON-stappen (5) zijn daarop gezet.
// Bij een tweede run of --restart staat de host al in Core: 'host registreren: overgeslagen' hoort dan.
// Containers staan op naam onder "containers" in fake-host.json (helpers: install_named_container_test.go).
// Een eerste installatie vraagt --yes (of een terminal); hervatten zonder --config niet.

func TestResumeAfterFailureSkipsFinishedSteps(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	// Eigen scenario zonder terugdraaien: de geslaagde stappen blijven staan.
	sc := writeInstallFile(t, "sc.json", `{"fail":{"database":"stuk"}}`)
	env, _ := installEnv(t)
	if code, _, _ := exec(t, env, "--adapter", "fake", "--scenario", sc, "install", "--config", path, "--yes"); code != 1 {
		t.Fatalf("eerste run: code %d", code)
	}

	// Scenario nu goed, zonder opties: config komt uit de bewaarde toestand.
	code, out, errs := exec(t, env, "--adapter", "fake", "install")
	if code != 0 || errs != "" {
		t.Fatalf("hervatten: code %d, stderr %q", code, errs)
	}
	if n := strings.Count(out, "overgeslagen (al klaar)"); n != 2 {
		t.Errorf("verwacht 2 overgeslagen stappen, kreeg %d:\n%s", n, out)
	}
	for _, want := range []string{"database inrichten: uitgevoerd", "container fosyx."} {
		if !strings.Contains(out, want) {
			t.Errorf("mist %q in:\n%s", want, out)
		}
	}
}

func TestInstallOnFinishedInstallationReportsHealthyWithURL(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	if code, _, errs := exec(t, env, "--adapter", "fake", "install", "--config", path, "--yes"); code != 0 {
		t.Fatalf("installeren: code %d, stderr %q", code, errs)
	}

	// Zonder enige optie: config en adapter komen uit de bewaarde toestand.
	code, out, errs := exec(t, env, "install")
	if code != 0 || errs != "" {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	for _, want := range []string{"Fosyx Core is al geïnstalleerd en gezond", "https://fosyx.example.org"} {
		if !strings.Contains(out, want) {
			t.Errorf("mist %q in:\n%s", want, out)
		}
	}

	code, out, _ = exec(t, env, "--json", "install")
	var res struct {
		Steps []struct{ Status string } `json:"steps"`
	}
	if code != 0 || json.Unmarshal([]byte(out), &res) != nil || len(res.Steps) != 5 {
		t.Fatalf("json: code %d, uitvoer %q", code, out)
	}
	for _, s := range res.Steps {
		if s.Status != "already_done" {
			t.Errorf("status = %q", s.Status)
		}
	}
	if code, out, _ := exec(t, env, "status"); code != 0 || !strings.HasPrefix(out, "1 installatie\n") {
		t.Errorf("status: code %d, uitvoer %q", code, out)
	}
}

func TestInstallRecreatesAContainerRemovedFromTheFakeHost(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, dir := installEnv(t)
	if code, _, _ := exec(t, env, "--adapter", "fake", "install", "--config", path, "--yes"); code != 0 {
		t.Fatal("installeren mislukt")
	}
	hostFile := filepath.Join(dir, "fake-host.json")
	if err := os.Remove(hostFile); err != nil {
		t.Fatal(err)
	}

	code, out, errs := exec(t, env, "--adapter", "fake", "install")
	if code != 0 || errs != "" {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	if strings.Contains(out, "al geïnstalleerd") || strings.Count(out, "container aanmaken: aangemaakt") != 1 ||
		strings.Count(out, "uitgevoerd") != 3 || !strings.Contains(out, "https://fosyx.example.org") {
		t.Errorf("alle stappen horen opnieuw te draaien (1 aangemaakt, 3 uitgevoerd), met URL:\n%s", out)
	}
	data, err := os.ReadFile(hostFile)
	if got := hostContainers(t, dir)["fosyx"]; err != nil || !strings.Contains(string(data), `"containers"`) || got.Status != "running" {
		t.Errorf("fake-host.json = %q, %v", data, err)
	}
}

// Een gestopte container met dezelfde instellingen wordt hergebruikt en gestart.
func TestInstallRepairsAStoppedContainer(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, dir := installEnv(t)
	if code, _, _ := exec(t, env, "--adapter", "fake", "install", "--config", path, "--yes"); code != 0 {
		t.Fatal("installeren mislukt")
	}
	setHostStatus(t, dir, "fosyx", "stopped")
	code, out, _ := exec(t, env, "--adapter", "fake", "install")
	if code != 0 || !strings.Contains(out, "container starten: uitgevoerd") {
		t.Errorf("code %d:\n%s", code, out)
	}
	if got := hostContainers(t, dir)["fosyx"]; got.Status != "running" {
		t.Errorf("container hoort weer te draaien: %+v", got)
	}
}

func TestInstallRestartStartsOverAfterConfirmation(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, dir := installEnv(t)
	if code, _, _ := exec(t, env, "--adapter", "fake", "install", "--config", path, "--yes"); code != 0 {
		t.Fatal("installeren mislukt")
	}

	// Zonder terminal en zonder --yes: weigeren met exitcode 1.
	code, out, errs := exec(t, env, "--adapter", "fake", "install", "--restart")
	if code != 1 || out != "" || !strings.Contains(errs, "--yes") {
		t.Errorf("zonder bevestiging: code %d, stdout %q, stderr %q", code, out, errs)
	}

	code, out, errs = exec(t, env, "--adapter", "fake", "install", "--restart", "--yes")
	if code != 0 || errs != "" {
		t.Fatalf("restart: code %d, stderr %q", code, errs)
	}
	// De host staat al in Core: alleen 'host registreren' mag overgeslagen zijn.
	if strings.Count(out, "overgeslagen") != 1 || !strings.Contains(out, "host registreren: overgeslagen") ||
		strings.Count(out, "container aanmaken: aangemaakt") != 1 ||
		strings.Count(out, "uitgevoerd") != 3 || !strings.Contains(out, "container fosyx.") {
		t.Errorf("alle stappen horen opnieuw te draaien (1 aangemaakt, 3 uitgevoerd, registratie overgeslagen):\n%s", out)
	}
	if got := hostContainers(t, dir)["fosyx"]; got.Status != "running" {
		t.Errorf("containers = %+v", hostContainers(t, dir))
	}
}

func TestInstallRestartWithoutHistoryJustInstalls(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	if code, _, errs := exec(t, env, "--adapter", "fake", "install", "--config", path, "--restart", "--yes"); code != 0 {
		t.Errorf("code %d, stderr %q", code, errs)
	}
	if code, _, errs := exec(t, env, "--adapter", "fake", "install", "--config", path, "--restart", "--yes"); code != 0 {
		t.Errorf("code %d, stderr %q", code, errs)
	}
}
