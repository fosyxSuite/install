package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"fosyxinstaller/features/adapters"
)

const (
	secToken = "GEHEIM-TOKEN-12345"
	secPass  = "GEHEIM-WW-12345"
	secSSH   = "GEHEIM-SSH-12345"
)

// originalAdapterSet is de echte NewSet, zodat herhaald vervangen in één test nooit wikkels stapelt.
var originalAdapterSet = adapters.NewSet

// countingPM telt lees- en schrijfacties; schrijfacties worden niet doorgegeven.
type countingPM struct {
	*adapters.FakeProxmox
	reads, writes *atomic.Int64
	readErr       error
}

func (c countingPM) write() error {
	c.writes.Add(1)
	return errors.New("schrijfactie niet toegestaan")
}
func (c countingPM) Version(ctx context.Context) (string, error) {
	c.reads.Add(1)
	if c.readErr != nil {
		return "", c.readErr
	}
	return c.FakeProxmox.Version(ctx)
}
func (c countingPM) Permissions(ctx context.Context) ([]string, error) {
	c.reads.Add(1)
	return c.FakeProxmox.Permissions(ctx)
}
func (c countingPM) Storages(ctx context.Context) ([]adapters.Storage, error) {
	c.reads.Add(1)
	return c.FakeProxmox.Storages(ctx)
}
func (c countingPM) Bridges(ctx context.Context) ([]adapters.Bridge, error) {
	c.reads.Add(1)
	return c.FakeProxmox.Bridges(ctx)
}

// Hersteld: de preflight leest SystemInfo; de leesfout moet daar ook optreden.
func (c countingPM) SystemInfo(ctx context.Context) (adapters.SystemInfo, error) {
	c.reads.Add(1)
	if c.readErr != nil {
		return adapters.SystemInfo{}, c.readErr
	}
	return c.FakeProxmox.SystemInfo(ctx)
}
func (c countingPM) StatusLXC(ctx context.Context, vmid int) (string, bool, error) {
	c.reads.Add(1)
	return c.FakeProxmox.StatusLXC(ctx, vmid)
}
func (c countingPM) GetContainer(ctx context.Context, n string) (adapters.ContainerInfo, bool, error) {
	c.reads.Add(1)
	return c.FakeProxmox.GetContainer(ctx, n)
}
func (c countingPM) CreateLXC(context.Context, adapters.LXCSpec) error { return c.write() }
func (c countingPM) StartLXC(context.Context, int) error               { return c.write() }
func (c countingPM) StopLXC(context.Context, int) error                { return c.write() }
func (c countingPM) DeleteLXC(context.Context, int) error              { return c.write() }
func (c countingPM) ExecInLXC(context.Context, int, []string) (adapters.ExecResult, error) {
	return adapters.ExecResult{}, c.write()
}
func (c countingPM) CreateContainer(context.Context, adapters.ContainerSpec) error { return c.write() }
func (c countingPM) StartContainer(context.Context, string) error                  { return c.write() }
func (c countingPM) DeleteContainer(context.Context, string) error                 { return c.write() }

// installCounting vervangt newAdapterSet door een telende variant en geeft de tellers terug.
func installCounting(t *testing.T, readErr error) (reads, writes *atomic.Int64) {
	t.Helper()
	reads, writes = new(atomic.Int64), new(atomic.Int64)
	old := newAdapterSet
	// Hersteld: altijd de echte NewSet wikkelen, ook bij herhaalde aanroepen in één test.
	newAdapterSet = func(kind string, sc adapters.Scenario, rc adapters.RealConfig) (adapters.Set, error) {
		set, err := originalAdapterSet(kind, sc, rc)
		if err != nil {
			return set, err
		}
		fp, ok := set.Proxmox.(*adapters.FakeProxmox)
		if !ok {
			t.Fatalf("verwacht FakeProxmox, kreeg %T", set.Proxmox)
		}
		set.Proxmox = countingPM{FakeProxmox: fp, reads: reads, writes: writes, readErr: readErr}
		return set, nil
	}
	t.Cleanup(func() { newAdapterSet = old })
	return reads, writes
}

// runDry voert `app --adapter fake [--json] install --dry-run [--yes] --config ...` uit.
func runDry(t *testing.T, config string, asJSON, yes bool, extra ...string) (code int, stdout, stderr, dbPath string) {
	t.Helper()
	dir := t.TempDir()
	dbPath = filepath.Join(dir, "app.db")
	t.Setenv("DB_DSN", "sqlite:"+dbPath)
	t.Setenv("DATA_DIR", dir)
	cfg := filepath.Join(dir, "install.json")
	if err := os.WriteFile(cfg, []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	args := []string{"--adapter", "fake"}
	if asJSON {
		args = append(args, "--json")
	}
	args = append(args, "install", "--dry-run")
	if yes {
		args = append(args, "--yes")
	}
	args = append(args, "--config", cfg)
	args = append(args, extra...)
	var so, se bytes.Buffer
	code = Run(args, &so, &se, "test")
	return code, so.String(), se.String(), dbPath
}

func goodConfig() string {
	return `{"host":"pve.lan","dhcp":true,"name":"fosyx","token":"` + secToken + `","password":"` + secPass +
		`","ssh_key":"` + secSSH + `","admin":{"username":"b","password_ref":"` + secPass + `"}}`
}

func assertNoSecrets(t *testing.T, label, so, se string) {
	t.Helper()
	for _, s := range []string{secToken, secPass, secSSH} {
		if strings.Contains(so, s) || strings.Contains(se, s) {
			t.Errorf("%s: geheim %s lekt:\nstdout=%s\nstderr=%s", label, s, so, se)
		}
	}
}

func TestDryRunHasZeroWritesOnAdapter(t *testing.T) {
	for _, asJSON := range []bool{false, true} {
		for _, yes := range []bool{false, true} {
			reads, writes := installCounting(t, nil)
			code, so, se, db := runDry(t, goodConfig(), asJSON, yes, "--token-id", secToken)
			t.Logf("json=%v yes=%v exit=%d reads=%d writes=%d\nstdout:\n%s\nstderr:\n%s",
				asJSON, yes, code, reads.Load(), writes.Load(), so, se)
			if code != 0 {
				t.Errorf("json=%v yes=%v: exit %d", asJSON, yes, code)
			}
			if writes.Load() != 0 {
				t.Errorf("json=%v yes=%v: schrijfacties = %d, wil 0", asJSON, yes, writes.Load())
			}
			if reads.Load() == 0 {
				t.Errorf("json=%v yes=%v: geen leesopvragingen gezien", asJSON, yes)
			}
			assertNoSecrets(t, "dry-run", so, se)
			if asJSON && !json.Valid([]byte(so)) {
				t.Errorf("geen geldige JSON: %s", so)
			}
			if _, err := os.Stat(db); err == nil {
				t.Errorf("SQLite-bestand %s bestaat na dry-run", db)
			}
		}
	}
}

func TestDryRunReadFailureHasNoSecretNoWritesNoFile(t *testing.T) {
	_, writes := installCounting(t, errors.New("verbinding mislukt"))
	code, so, se, db := runDry(t, goodConfig(), true, false)
	t.Logf("exit=%d\nstdout:\n%s\nstderr:\n%s", code, so, se)
	if code == 0 {
		t.Errorf("verwacht niet-nul exitcode")
	}
	if writes.Load() != 0 {
		t.Errorf("schrijfacties = %d", writes.Load())
	}
	assertNoSecrets(t, "leesfout", so, se)
	if _, err := os.Stat(db); err == nil {
		t.Errorf("SQLite-bestand bestaat na mislukte dry-run")
	}
}

func TestDryRunInvalidConfigsLeakNothing(t *testing.T) {
	cases := map[string]string{
		"kapotte json":    `{"host":"pve.lan","password":"` + secPass + `","token":"` + secToken,
		"afgebroken host": `{"host":"` + secToken + `x`,
		"host verkeerd":   `{"host":["` + secToken + `"],"password":"` + secPass + `"}`,
		"dhcp verkeerd":   `{"host":"pve.lan","dhcp":"` + secSSH + `"}`,
		"geen host":       `{"token":"` + secToken + `","password":"` + secPass + `","ssh_key":"` + secSSH + `"}`,
		"admin verkeerd":  `{"host":"pve.lan","admin":"` + secPass + `"}`,
		"geen object":     `"` + secToken + `"`,
		"admin_user fout": `{"host":"pve.lan","admin_user":{"x":"` + secSSH + `"}}`,
	}
	for name, content := range cases {
		_, writes := installCounting(t, nil)
		code, so, se, _ := runDry(t, content, false, false, "--token-id", secToken)
		if code == 0 {
			t.Errorf("%s: exit 0, verwacht niet-nul", name)
		}
		if writes.Load() != 0 {
			t.Errorf("%s: schrijfacties = %d", name, writes.Load())
		}
		assertNoSecrets(t, name, so, se)
	}
}
