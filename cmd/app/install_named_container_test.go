package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type hostContainer struct {
	Spec   map[string]any `json:"spec"`
	Status string         `json:"status"`
}

// hostContainers leest de containers op naam uit fake-host.json (nil als er geen zijn).
func hostContainers(t *testing.T, dir string) map[string]hostContainer {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, "fake-host.json"))
	if err != nil {
		return nil
	}
	var f struct {
		Containers map[string]hostContainer `json:"containers"`
	}
	if err := json.Unmarshal(data, &f); err != nil {
		t.Fatalf("fake-host.json: %v\n%s", err, data)
	}
	return f.Containers
}

// setHostStatus zet de status van een container op naam in fake-host.json.
func setHostStatus(t *testing.T, dir, name, status string) {
	t.Helper()
	path := filepath.Join(dir, "fake-host.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	raw["containers"].(map[string]any)[name].(map[string]any)["status"] = status
	out, _ := json.MarshalIndent(raw, "", "  ")
	if err := os.WriteFile(path, out, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestInstallCreatesContainerOnNameInFakeHost(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, dir := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "--json", "install", "--config", path, "--yes")
	if code != 0 || !strings.Contains(out, `"uitkomst":"aangemaakt"`) {
		t.Fatalf("code %d, out %q, err %q", code, out, errs)
	}
	got, ok := hostContainers(t, dir)["fosyx"]
	if !ok || got.Status != "running" || got.Spec["storage"] != "local-lvm" {
		t.Errorf("containers = %+v", hostContainers(t, dir))
	}
	data, _ := os.ReadFile(filepath.Join(dir, "fake-host.json"))
	if strings.Contains(string(data), `"100"`) {
		t.Errorf("geen VMID-container verwacht: %s", data)
	}
}

func TestInstallSecondRunReusesNamedContainerWithoutError(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	if code, _, errs := exec(t, env, "--adapter", "fake", "install", "--config", path, "--yes"); code != 0 {
		t.Fatalf("eerste run: %d %s", code, errs)
	}
	code, out, errs := exec(t, env, "--adapter", "fake", "install", "--config", path, "--yes")
	if code != 0 || errs != "" || strings.Contains(out, "bestaat al: ") || strings.Contains(out, "container 100 bestaat al") {
		t.Errorf("tweede run: code %d, out %q, err %q", code, out, errs)
	}
}

func TestInstallStoppedContainerWithSameSettingsIsReusedAndStarted(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, dir := installEnv(t)
	if code, _, _ := exec(t, env, "--adapter", "fake", "install", "--config", path, "--yes"); code != 0 {
		t.Fatal("installeren mislukt")
	}
	setHostStatus(t, dir, "fosyx", "stopped")
	code, _, errs := exec(t, env, "--adapter", "fake", "install", "--config", path, "--yes")
	if code != 0 || errs != "" {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	if got := hostContainers(t, dir)["fosyx"]; got.Status != "running" {
		t.Errorf("container = %+v", got)
	}
}

func TestInstallContainerWithOtherSettingsFailsAndLeavesHostUnchanged(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, dir := installEnv(t)
	seed := `{"containers":{"fosyx":{"spec":{"name":"fosyx","storage":"data","bridge":"vmbr0","dhcp":true,"memory_mb":1,"cores":1,"disk_gb":1,"template":"x"},"status":"stopped"}}}`
	hostFile := filepath.Join(dir, "fake-host.json")
	if err := os.WriteFile(hostFile, []byte(seed), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, errs := exec(t, env, "--adapter", "fake", "install", "--config", path, "--yes")
	if code != 1 || out != "" {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errs)
	}
	for _, want := range []string{"fosyx", "opslag: data ≠ local-lvm", "create-container"} {
		if !strings.Contains(errs, want) {
			t.Errorf("mist %q in:\n%s", want, errs)
		}
	}
	if data, _ := os.ReadFile(hostFile); string(data) != seed {
		t.Errorf("fake-host.json is gewijzigd:\n%s", data)
	}
}

func TestInstallStartFailureShowsCauseAndNextStepWithoutHalfContainer(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	scen := writeInstallFile(t, "scenario.json", `{"fail":{"start":"start stuk"}}`)
	env, dir := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "--scenario", scen, "install", "--config", path, "--yes")
	if code != 1 || out != "" {
		t.Fatalf("code %d, stdout %q", code, out)
	}
	for _, want := range []string{"create-container", "start stuk", "; volgende stap: database"} {
		if !strings.Contains(errs, want) {
			t.Errorf("mist %q in:\n%s", want, errs)
		}
	}
	if len(hostContainers(t, dir)) != 0 {
		t.Errorf("halve container in fake-host.json: %+v", hostContainers(t, dir))
	}
}

func TestStatusAfterDatabaseFailureShowsNamedContainerStepsRolledBack(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, dir := installEnv(t)
	code, _, _ := exec(t, env, "--adapter", "fake", "--scenario", "database-faalt", "install", "--config", path, "--yes")
	if code != 1 {
		t.Fatalf("code %d", code)
	}
	_, st, _ := exec(t, env, "status")
	for _, name := range []string{"create-container", "start-container"} {
		if got := stepText(st, name); got != "teruggedraaid" {
			t.Errorf("%s: %q\n%s", name, got, st)
		}
	}
	if got := stepText(st, "database"); got == "voltooid" || got == "" {
		t.Errorf("database: %q\n%s", got, st)
	}
	if len(hostContainers(t, dir)) != 0 {
		t.Errorf("container hoort verwijderd te zijn: %+v", hostContainers(t, dir))
	}
}
