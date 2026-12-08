package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fosyxinstaller/features/adapters"
)

func TestParseProxmoxArgsSSH(t *testing.T) {
	a, err := parseProxmoxArgs([]string{"--ssh", "root@192.0.2.10", "--hostkey-fingerprint", "SHA256:x"})
	if err != nil || a.SSH != "root@192.0.2.10" || a.Fingerprint != "SHA256:x" || a.Name != "pve-remote" {
		t.Errorf("got %+v, %v", a, err)
	}
	for _, bad := range [][]string{
		{"--ssh", "root@h"},
		{"--ssh", "root@h", "--local", "--hostkey-fingerprint", "SHA256:x"},
	} {
		if _, err := parseProxmoxArgs(bad); err == nil {
			t.Errorf("%v moet falen", bad)
		}
	}
}

func TestProxmoxInstallRemoteShowsStepsAndRegistersHost(t *testing.T) {
	trustEnv(t)
	code, stdout, stderr := trustRun(strings.NewReader(""), "proxmox", "install", "--ssh", "root@192.0.2.10",
		"--hostkey-fingerprint", adapters.FakeFingerprint, "--adapter", "fake")
	if code != 0 || !strings.Contains(strings.ToLower(stdout), "repository") {
		t.Fatalf("code %d stdout %q stderr %q", code, stdout, stderr)
	}
	_, list, _ := trustRun(strings.NewReader(""), "host", "list")
	if !strings.Contains(list, "pve-remote") || !strings.Contains(list, "192.0.2.10") {
		t.Errorf("host ontbreekt: %q", list)
	}
}

func TestProxmoxInstallRemoteWrongFingerprintIsRefused(t *testing.T) {
	trustEnv(t)
	code, stdout, stderr := trustRun(strings.NewReader(""), "proxmox", "install", "--ssh", "root@192.0.2.10",
		"--hostkey-fingerprint", "SHA256:x", "--adapter", "fake")
	if code != 1 || stdout != "" || stderr == "" {
		t.Fatalf("code %d stdout %q stderr %q", code, stdout, stderr)
	}
	_, list, _ := trustRun(strings.NewReader(""), "host", "list")
	if strings.Contains(list, "pve-remote") {
		t.Errorf("geen host verwacht: %q", list)
	}
}

func TestProxmoxInstallRemoteResumesAfterConnectionDrop(t *testing.T) {
	trustEnv(t)
	sc := filepath.Join(t.TempDir(), "s.json")
	if err := os.WriteFile(sc, []byte(`{"fail":{"proxmox-packages":"verbinding verbroken"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	args := []string{"proxmox", "install", "--ssh", "root@192.0.2.10", "--hostkey-fingerprint", adapters.FakeFingerprint, "--adapter", "fake"}
	code, _, stderr := trustRun(strings.NewReader(""), append(args, "--scenario", sc)...)
	if code != 1 || !strings.Contains(stderr, "verbinding verbroken") {
		t.Fatalf("eerste run: code %d stderr %q", code, stderr)
	}
	code, _, stderr = trustRun(strings.NewReader(""), args...)
	if code != 0 {
		t.Fatalf("tweede run: code %d stderr %q", code, stderr)
	}
	_, list, _ := trustRun(strings.NewReader(""), "host", "list")
	if !strings.Contains(list, "pve-remote") {
		t.Errorf("host ontbreekt: %q", list)
	}
}

func TestProxmoxInstallRemoteWithoutFingerprintIsUsageError(t *testing.T) {
	code, stdout, _ := proxmoxRun(t, "proxmox", "install", "--ssh", "root@192.0.2.10", "--adapter", "fake")
	if code != 2 || stdout != "" {
		t.Errorf("code %d stdout %q", code, stdout)
	}
}
