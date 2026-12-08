package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var planDHCPArgs = []string{"plan", "--host", "pve1", "--storage", "local-lvm", "--bridge", "vmbr0", "--dhcp", "--name", "fosyx-core", "--domain", "fosyx.example"}

// planCLI voert `app --adapter fake <args>` uit (nepadapter, geen echte host).
func planCLI(t *testing.T, dir string, args ...string) (int, string, string) {
	t.Helper()
	return secretCLI(t, dir, "", append([]string{"--adapter", "fake"}, args...)...)
}

func writeScenario(t *testing.T, dir, content string) string {
	t.Helper()
	p := filepath.Join(dir, "scenario.json")
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestPlanSavesAndShowsTheSamePlan(t *testing.T) {
	dir := t.TempDir()
	code, out, errs := planCLI(t, dir, planDHCPArgs...)
	if code != 0 || errs != "" {
		t.Fatalf("plan: %d %q", code, errs)
	}
	for _, want := range []string{"pve1", "local-lvm", "vmbr0", "DHCP", "fosyx-core", "fosyx.example"} {
		if !strings.Contains(out, want) {
			t.Errorf("plan mist %q: %s", want, out)
		}
	}
	code, shown, errs := secretCLI(t, dir, "", "plan", "show")
	if code != 0 || errs != "" || shown != out {
		t.Errorf("show: %d %q (stderr %q), wil %q", code, shown, errs, out)
	}
}

func TestPlanJSONAndShowJSON(t *testing.T) {
	dir := t.TempDir()
	args := append([]string{"--json"}, planDHCPArgs...)
	code, out, _ := planCLI(t, dir, args...)
	var got map[string]any
	if code != 0 || json.Unmarshal([]byte(out), &got) != nil || got["naam"] != "fosyx-core" || got["dhcp"] != true {
		t.Fatalf("plan --json: %d %q", code, out)
	}
	code, shown, _ := secretCLI(t, dir, "", "--json", "plan", "show")
	if code != 0 || shown != out {
		t.Errorf("show --json: %d %q", code, shown)
	}
}

func TestPlanInvalidIPIsUsageError(t *testing.T) {
	dir := t.TempDir()
	code, out, errs := planCLI(t, dir, "plan", "--host", "pve1", "--storage", "local-lvm", "--bridge", "vmbr0", "--ip", "abc", "--gateway", "10.0.0.1", "--name", "n", "--domain", "fosyx.example")
	if code != 2 || out != "" || !strings.Contains(errs, "192.168.1.50/24") {
		t.Errorf("code %d, stdout %q, stderr %q", code, out, errs)
	}
	if c, _, _ := secretCLI(t, dir, "", "plan", "show"); c != 1 {
		t.Errorf("er mag niets zijn opgeslagen, show gaf %d", c)
	}
}

func TestPlanMissingNameNamesTheFlag(t *testing.T) {
	code, _, errs := planCLI(t, t.TempDir(), "plan", "--host", "pve1", "--storage", "local-lvm", "--bridge", "vmbr0", "--dhcp", "--domain", "fosyx.example")
	if code != 2 || !strings.Contains(errs, "--name") {
		t.Errorf("code %d, stderr %q", code, errs)
	}
}

func TestPlanShowWithoutPlanGivesHint(t *testing.T) {
	code, out, errs := secretCLI(t, t.TempDir(), "", "plan", "show")
	if code != 1 || out != "" || !strings.Contains(errs, "app plan") {
		t.Errorf("code %d, stdout %q, stderr %q", code, out, errs)
	}
}

func TestPlanConfigFileAndFlagWinsOverFile(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "bestand.json")
	content := `{"host":"pve1","storage":"local-lvm","bridge":"vmbr0","dhcp":true,"name":"uit-bestand","domain":"fosyx.example"}`
	if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, errs := planCLI(t, dir, "plan", "--config", file)
	if code != 0 || !strings.Contains(out, "uit-bestand") {
		t.Fatalf("bestand: %d %q %q", code, out, errs)
	}
	code, out, errs = planCLI(t, dir, "plan", "--config", file, "--name", "uit-vlag")
	if code != 0 || !strings.Contains(out, "uit-vlag") || strings.Contains(out, "uit-bestand") {
		t.Fatalf("vlag: %d %q %q", code, out, errs)
	}
	if _, shown, _ := secretCLI(t, dir, "", "plan", "show"); !strings.Contains(shown, "uit-vlag") {
		t.Errorf("show: %q", shown)
	}
}

func TestPlanConfigYAMLWithStaticNetwork(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "plan.yaml")
	content := "host: pve1\nstorage: local-lvm\nbridge: vmbr0\nip: 192.168.1.50/24\ngateway: 192.168.1.1\nname: fosyx-core\ndomain: fosyx.example\n"
	if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, errs := planCLI(t, dir, "plan", "--config", file)
	if code != 0 || !strings.Contains(out, "192.168.1.50/24") || !strings.Contains(out, "192.168.1.1") {
		t.Errorf("code %d, stdout %q, stderr %q", code, out, errs)
	}
}

func TestPlanUnreadableConfigIsAFailure(t *testing.T) {
	code, _, errs := planCLI(t, t.TempDir(), "plan", "--config", "/bestaat/niet.json")
	if code != 1 || errs == "" {
		t.Errorf("code %d, stderr %q", code, errs)
	}
}

func TestPlanUnknownBridgeListsAvailableBridges(t *testing.T) {
	dir := t.TempDir()
	args := append([]string{}, planDHCPArgs...)
	args[6] = "vmbr9"
	code, out, errs := planCLI(t, dir, args...)
	if code != 1 || out != "" || !strings.Contains(errs, "vmbr9") || !strings.Contains(errs, "vmbr0") {
		t.Errorf("code %d, stdout %q, stderr %q", code, out, errs)
	}
	if c, _, _ := secretCLI(t, dir, "", "plan", "show"); c != 1 {
		t.Errorf("er mag niets zijn opgeslagen, show gaf %d", c)
	}
}

func TestPlanUnknownStorageListsAvailableStorage(t *testing.T) {
	args := append([]string{}, planDHCPArgs...)
	args[4] = "nep-opslag"
	code, out, errs := planCLI(t, t.TempDir(), args...)
	if code != 1 || out != "" || !strings.Contains(errs, "nep-opslag") || !strings.Contains(errs, "local-lvm") || !strings.Contains(errs, "local ") {
		t.Errorf("code %d, stdout %q, stderr %q", code, out, errs)
	}
}

func TestPlanStorageWithTooLittleSpaceShowsFreeSpace(t *testing.T) {
	dir := t.TempDir()
	sc := writeScenario(t, dir, `{"storages":[{"name":"local-lvm","content":["rootdir"],"free_bytes":5368709120,"active":true}]}`)
	args := append([]string{"--scenario", sc}, planDHCPArgs...)
	code, out, errs := planCLI(t, dir, args...)
	if code != 1 || out != "" || !strings.Contains(errs, "5.0 GB") || !strings.Contains(errs, "8 GB") {
		t.Errorf("code %d, stdout %q, stderr %q", code, out, errs)
	}
	if c, _, _ := secretCLI(t, dir, "", "plan", "show"); c != 1 {
		t.Errorf("er mag niets zijn opgeslagen, show gaf %d", c)
	}
}

func TestPlanNonInteractiveMissingBridgeProposesOneAndSavesNothing(t *testing.T) {
	dir := t.TempDir()
	code, out, errs := planCLI(t, dir, "plan", "--host", "pve1", "--storage", "local-lvm", "--dhcp", "--name", "fosyx-core", "--domain", "fosyx.example")
	if code != 2 || out != "" || !strings.Contains(errs, "--bridge") || !strings.Contains(errs, "vmbr0") {
		t.Errorf("code %d, stdout %q, stderr %q", code, out, errs)
	}
	if c, _, _ := secretCLI(t, dir, "", "plan", "show"); c != 1 {
		t.Errorf("er mag niets zijn opgeslagen, show gaf %d", c)
	}
}

func TestPlanNonInteractiveMissingStorageProposesFirstSuitable(t *testing.T) {
	code, out, errs := planCLI(t, t.TempDir(), "plan", "--host", "pve1", "--bridge", "vmbr0", "--dhcp", "--name", "fosyx-core", "--domain", "fosyx.example")
	if code != 2 || out != "" || !strings.Contains(errs, "--storage local-lvm") {
		t.Errorf("code %d, stdout %q, stderr %q", code, out, errs)
	}
}
