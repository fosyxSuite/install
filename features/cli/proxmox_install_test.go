package cli

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestParseProxmoxArgs(t *testing.T) {
	tests := []struct {
		args []string
		want proxmoxArgs
		ok   bool
	}{
		{[]string{"--local"}, proxmoxArgs{Local: true, Name: "pve-local"}, true},
		{[]string{"--local", "--dry-run", "--name", "pve1"}, proxmoxArgs{Local: true, DryRun: true, Name: "pve1"}, true},
		{[]string{}, proxmoxArgs{}, false},
		{[]string{"--local", "--onbekend"}, proxmoxArgs{}, false},
		{[]string{"--local", "los"}, proxmoxArgs{}, false},
	}
	for _, tt := range tests {
		got, err := parseProxmoxArgs(tt.args)
		if (err == nil) != tt.ok || (tt.ok && !reflect.DeepEqual(got, tt.want)) {
			t.Errorf("%v: got %+v, %v", tt.args, got, err)
		}
	}
}

func TestFormatProxmoxSteps(t *testing.T) {
	msg := proxmoxMessages("nl")
	steps := []string{"proxmox-repository", "proxmox-network"}
	dry := formatProxmoxSteps(steps, true, msg)
	if !strings.Contains(dry, msg["proxmoxPlanHead"]) || !strings.Contains(dry, "1. Repository") || !strings.Contains(dry, "2. Netwerk") {
		t.Errorf("dry-run tekst: %q", dry)
	}
	if run := formatProxmoxSteps(steps, false, msg); !strings.Contains(run, msg["proxmoxRunHead"]) || strings.Contains(run, "dry-run") {
		t.Errorf("run tekst: %q", run)
	}
}

func proxmoxRun(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	trustEnv(t)
	return trustRun(strings.NewReader(""), args...)
}

func TestProxmoxInstallDryRunShowsStepsAndChangesNothing(t *testing.T) {
	trustEnv(t)
	code, stdout, stderr := trustRun(strings.NewReader(""), "proxmox", "install", "--local", "--dry-run", "--adapter", "fake")
	low := strings.ToLower(stdout)
	if code != 0 || stderr != "" {
		t.Fatalf("code %d stderr %q", code, stderr)
	}
	for _, w := range []string{"repository", "pakketten", "opslag", "netwerk"} {
		if !strings.Contains(low, w) {
			t.Errorf("stap %q ontbreekt in %q", w, stdout)
		}
	}
	_, list, _ := trustRun(strings.NewReader(""), "host", "list")
	if strings.Contains(list, "pve-local") {
		t.Errorf("dry-run mag geen host registreren: %q", list)
	}
}

func TestProxmoxInstallOnFakeDebianRegistersHost(t *testing.T) {
	trustEnv(t)
	code, stdout, stderr := trustRun(strings.NewReader(""), "proxmox", "install", "--local", "--adapter", "fake")
	if code != 0 {
		t.Fatalf("code %d stdout %q stderr %q", code, stdout, stderr)
	}
	if strings.Contains(stdout+stderr, "fake-token-secret") {
		t.Error("geheim in uitvoer")
	}
	code, list, _ := trustRun(strings.NewReader(""), "host", "list")
	if code != 0 || !strings.Contains(list, "pve-local") {
		t.Errorf("host moet in de lijst staan: code %d %q", code, list)
	}
}

func TestProxmoxInstallUnsupportedMachineShowsReason(t *testing.T) {
	trustEnv(t)
	code, stdout, stderr := trustRun(strings.NewReader(""), "proxmox", "install", "--local", "--adapter", "fake", "--scenario", "niet-ondersteund")
	if code != 1 || !strings.Contains(strings.ToLower(stderr), "ubuntu") || stdout != "" {
		t.Fatalf("code %d stdout %q stderr %q", code, stdout, stderr)
	}
	_, list, _ := trustRun(strings.NewReader(""), "host", "list")
	if strings.Contains(list, "pve-local") {
		t.Errorf("geen host verwacht: %q", list)
	}
}

func TestProxmoxInstallStepFailureRollsBackAndRegistersNothing(t *testing.T) {
	trustEnv(t)
	sc := filepath.Join(t.TempDir(), "s.json")
	if err := os.WriteFile(sc, []byte(`{"fail":{"proxmox-packages":"apt faalde"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	code, _, stderr := trustRun(strings.NewReader(""), "proxmox", "install", "--local", "--adapter", "fake", "--scenario", sc)
	if code != 1 || !strings.Contains(stderr, "apt faalde") || !strings.Contains(stderr, "teruggedraaid") {
		t.Fatalf("code %d stderr %q", code, stderr)
	}
	_, list, _ := trustRun(strings.NewReader(""), "host", "list")
	if strings.Contains(list, "pve-local") {
		t.Errorf("geen host verwacht: %q", list)
	}
}

func TestProxmoxInstallWithoutLocalIsUsageError(t *testing.T) {
	code, stdout, stderr := proxmoxRun(t, "proxmox", "install", "--adapter", "fake")
	if code != 2 || stdout != "" || !strings.Contains(stderr, "--local") {
		t.Errorf("code %d stdout %q stderr %q", code, stdout, stderr)
	}
}

func TestHelpListsProxmoxInstall(t *testing.T) {
	code, stdout, _ := proxmoxRun(t, "help")
	if code != 0 || !strings.Contains(stdout, "proxmox install") {
		t.Errorf("help moet 'proxmox install' tonen: %q", stdout)
	}
}
