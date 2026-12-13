package cli

import (
	"context"
	"errors"
	"strings"
	"testing"

	"fosyxinstaller/features/adapters"
)

type stubPM struct {
	adapters.ProxmoxClient
	nodes    []string
	storages []adapters.Storage
	bridges  []adapters.Bridge
	err      error
}

func (s *stubPM) Nodes(context.Context) ([]string, error) { return s.nodes, s.err }
func (s *stubPM) Storages(context.Context) ([]adapters.Storage, error) {
	return s.storages, s.err
}
func (s *stubPM) Bridges(context.Context) ([]adapters.Bridge, error) { return s.bridges, s.err }

func stubConnect(t *testing.T, pm *stubPM, seen *[]adapters.RealConfig) {
	t.Helper()
	old := wizardConnect
	wizardConnect = func(rc adapters.RealConfig) (wizardProxmox, error) {
		if seen != nil {
			*seen = append(*seen, rc)
		}
		return pm, nil
	}
	t.Cleanup(func() { wizardConnect = old })
}

func askConn(t *testing.T, in string) (wizardConn, string, error) {
	t.Helper()
	var out strings.Builder
	w := wizardIO{in: newReader(in), out: testOutput(&out), temp: &wizardTemp{}}
	c, err := askWizardConnection(context.Background(), w)
	return c, out.String(), err
}

func TestConnectionAsksAddressPortTokenThenDefaultsAndUsesEnvSecret(t *testing.T) {
	t.Setenv(adapters.EnvToken, "S3CR3T")
	var seen []adapters.RealConfig
	stubConnect(t, &stubPM{nodes: []string{"pve1"}}, &seen)
	c, out, err := askConn(t, "pve.lan\n\n\n\n")
	if err != nil || c.Node != "pve1" || c.Port != "8006" || c.TokenID != "root@pam!fosyx" {
		t.Fatalf("%+v %v", c, err)
	}
	if strings.Index(out, "Adres van Proxmox") > strings.Index(out, "Poort") || strings.Contains(out, "S3CR3T") {
		t.Fatalf("volgorde of geheim: %q", out)
	}
	if len(seen) == 0 || seen[0].Secret != "S3CR3T" {
		t.Fatalf("geheim uit omgeving niet gebruikt: %+v", seen)
	}
}

func TestConnectionFailureShowsReadableMessageWithoutSecretAndAsksAgain(t *testing.T) {
	t.Setenv(adapters.EnvToken, "S3CR3T")
	pm := &stubPM{err: errors.New("Proxmox API GET /nodes: status 401: S3CR3T")}
	stubConnect(t, pm, nil)
	_, out, err := askConn(t, "pve.lan\n\n\npve.lan\n\n\npve.lan\n\n\n")
	if err == nil || strings.Contains(out, "S3CR3T") || strings.Count(out, "Adres van Proxmox") < 2 {
		t.Fatalf("err %v out %q", err, out)
	}
	if !strings.Contains(out, "token") {
		t.Fatalf("geen leesbare 401-melding: %q", out)
	}
}

func TestProposeStorage(t *testing.T) {
	rd := []string{"rootdir"}
	cases := []struct {
		name string
		in   []adapters.Storage
		want string
		ok   bool
	}{
		{"local-lvm wint", []adapters.Storage{{Name: "ceph", Content: rd}, {Name: "local-lvm", Content: rd}}, "local-lvm", true},
		{"local-lvm zonder rootdir", []adapters.Storage{{Name: "local-lvm", Content: []string{"images"}}, {Name: "x", Content: rd}}, "x", true},
		{"geen geschikte", []adapters.Storage{{Name: "local", Content: []string{"iso"}}}, "", false},
	}
	for _, c := range cases {
		got, ok := proposeStorage(c.in)
		if got != c.want || ok != c.ok {
			t.Errorf("%s: %q %v", c.name, got, ok)
		}
	}
}

func TestProposeBridge(t *testing.T) {
	if got := proposeBridge([]adapters.Bridge{{Name: "vmbr1"}, {Name: "vmbr0"}}); got != "vmbr0" {
		t.Errorf("got %q", got)
	}
	if got := proposeBridge([]adapters.Bridge{{Name: "vmbr5"}, {Name: "vmbr6"}}); got != "vmbr5" {
		t.Errorf("got %q", got)
	}
	if got := proposeBridge(nil); got != "" {
		t.Errorf("got %q", got)
	}
}

func TestWizardRealArgsNeverContainSecret(t *testing.T) {
	args := wizardRealArgs(wizardConn{Address: "pve.lan", Port: "8006", TokenID: "root@pam!fosyx", Secret: "GEHEIM", Node: "pve1"})
	joined := strings.Join(args, " ")
	if strings.Contains(joined, "GEHEIM") || !strings.Contains(joined, "--address pve.lan:8006") ||
		!strings.Contains(joined, "--token-id root@pam!fosyx") || !strings.Contains(joined, "--node pve1") {
		t.Fatalf("%q", joined)
	}
}

func TestWizardConnMessageHidesSecret(t *testing.T) {
	m := wizardConnMessage(errors.New("status 403: GEHEIM"), wizardConn{Secret: "GEHEIM"})
	if m == "" || strings.Contains(m, "GEHEIM") {
		t.Fatalf("%q", m)
	}
}

func TestRealWizardNoSuitableStorageExits1(t *testing.T) {
	wizardEnv(t, true)
	t.Setenv(adapters.EnvToken, "S")
	stubConnect(t, &stubPM{nodes: []string{"pve1"}, storages: []adapters.Storage{{Name: "local", Content: []string{"iso"}}}}, nil)
	// Na adres, poort en token-id vraagt de wizard ook de node-keuze (vierde lege regel).
	code, _, stderr := trustRun(strings.NewReader("pve.lan\n\n\n\n"), "--adapter", "real", "wizard")
	if code != 1 || !strings.Contains(stderr, "opslag") {
		t.Fatalf("code %d stderr %q", code, stderr)
	}
}
