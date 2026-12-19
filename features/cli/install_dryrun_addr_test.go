package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fosyxinstaller/features/adapters"
)

func dryRunCfgFile(t *testing.T) string {
	t.Helper()
	cfg := wizardConfig(wizardAnswers{Host: "pve1", Storage: "local-lvm", Bridge: "vmbr0", DHCP: true,
		Name: wizardDefaultName, Domain: wizardDefaultDomain, AdminUser: wizardDefaultAdmin})
	data, err := wizardConfigJSON(cfg)
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "c.json")
	if err := os.WriteFile(p, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestDryRunAcceptsConnectionFlags(t *testing.T) {
	trustEnv(t)
	f := dryRunCfgFile(t)
	code, stdout, stderr := trustRun(strings.NewReader(""), "--adapter", "fake", "install", "--dry-run", "--config", f,
		"--address", "h:8006", "--port", "8006", "--token-id", "t", "--node", "pve", "--cert-fingerprint", "AA:BB")
	if code != 0 || stdout == "" || strings.Contains(stderr, "Gebruik") {
		t.Fatalf("code %d stdout %q stderr %q", code, stdout, stderr)
	}
	code, _, _ = trustRun(strings.NewReader(""), "--adapter", "fake", "install", "--dry-run", "--config", f, "--bestaatniet")
	if code != 2 {
		t.Fatalf("onbekende vlag: code %d", code)
	}
}

func TestDryRunAcceptsWizardRealArgs(t *testing.T) {
	trustEnv(t)
	f := dryRunCfgFile(t)
	args := append([]string{"--adapter", "fake", "install", "--dry-run", "--config", f},
		wizardRealArgs(wizardConn{Address: "pve.lan", Port: "8006", TokenID: "root@pam!fosyx", Node: "pve1", CertFP: "AA:BB", Secret: "GEHEIM"})...)
	code, stdout, stderr := trustRun(strings.NewReader(""), args...)
	if code != 0 || strings.Contains(stdout+stderr, "GEHEIM") {
		t.Fatalf("code %d stdout %q stderr %q", code, stdout, stderr)
	}
}

func TestDryRunPreflightAddress(t *testing.T) {
	trustEnv(t)
	f := dryRunCfgFile(t)
	var seen []adapters.RealConfig
	old := newAdapterSet
	newAdapterSet = func(kind string, sc adapters.Scenario, rc adapters.RealConfig) (adapters.Set, error) {
		seen = append(seen, rc)
		return old(kind, sc, rc)
	}
	t.Cleanup(func() { newAdapterSet = old })
	trustRun(strings.NewReader(""), "--adapter", "fake", "install", "--dry-run", "--config", f, "--address", "h", "--port", "9000")
	trustRun(strings.NewReader(""), "--adapter", "fake", "install", "--dry-run", "--config", f)
	if len(seen) != 2 || seen[0].Address != joinAddress("h", "9000") || seen[1].Address != "pve1" {
		t.Fatalf("%+v", seen)
	}
}

func TestWizardRealDeclineShowsOverviewWithoutUsage(t *testing.T) {
	wizardEnv(t, true)
	t.Setenv(adapters.EnvToken, "S3CR3T")
	stubConnect(t, &stubPM{nodes: []string{"pve1"},
		storages: []adapters.Storage{{Name: "local-lvm", Content: []string{"rootdir"}}},
		bridges:  []adapters.Bridge{{Name: "vmbr0"}}}, nil)
	old := newAdapterSet
	newAdapterSet = func(_ string, sc adapters.Scenario, rc adapters.RealConfig) (adapters.Set, error) {
		return old(adapters.AdapterFake, sc, rc)
	}
	t.Cleanup(func() { newAdapterSet = old })
	in := "pve.lan\n\n\n\n" + strings.Repeat("\n", 8) + "n\n"
	code, stdout, stderr := trustRun(strings.NewReader(in), "--adapter", "real", "wizard")
	all := stdout + stderr
	// Hersteld: de wizardvraag "Gebruikersnaam ..." bevat "Gebruik"; controleer nu op de echte gebruiksmelding van de dry-run.
	if strings.Contains(all, "Gebruik: app install") || strings.Contains(all, "S3CR3T") {
		t.Fatalf("code %d out %q", code, all)
	}
	if code != 0 || !strings.Contains(stdout, "Er is niets veranderd.") {
		t.Fatalf("code %d stdout %q stderr %q", code, stdout, stderr)
	}
}
