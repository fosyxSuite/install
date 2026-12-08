package adapters

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFakeLXCLifecycle(t *testing.T) {
	ctx := context.Background()
	f := NewFakeProxmox(Scenario{})
	if _, err := f.ExecInLXC(ctx, 100, []string{"true"}); err == nil {
		t.Error("exec in onbekende container moet falen")
	}
	if err := f.CreateLXC(ctx, LXCSpec{VMID: 100}); err != nil {
		t.Fatal(err)
	}
	if err := f.CreateLXC(ctx, LXCSpec{VMID: 100}); err == nil {
		t.Error("dubbel aanmaken moet falen")
	}
	if _, err := f.ExecInLXC(ctx, 100, []string{"true"}); err == nil {
		t.Error("exec in gestopte container moet falen")
	}
	if err := f.StartLXC(ctx, 100); err != nil {
		t.Fatal(err)
	}
	if res, err := f.ExecInLXC(ctx, 100, []string{"true"}); err != nil || res.ExitCode != 0 {
		t.Errorf("exec: %+v %v", res, err)
	}
	if err := f.StopLXC(ctx, 100); err != nil {
		t.Fatal(err)
	}
	if err := f.DeleteLXC(ctx, 100); err != nil {
		t.Fatal(err)
	}
	if err := f.DeleteLXC(ctx, 100); err == nil {
		t.Error("verwijderen van onbekende container moet falen")
	}
}

func TestFakeStepFailure(t *testing.T) {
	f := NewFakeProxmox(Scenario{Fail: map[string]string{StepCreate: "geen ruimte"}})
	err := f.CreateLXC(context.Background(), LXCSpec{VMID: 1})
	if !errors.Is(err, ErrStepFailed) || !strings.Contains(err.Error(), "geen ruimte") {
		t.Errorf("fout %v", err)
	}
}

func TestFakeSSH(t *testing.T) {
	ctx := context.Background()
	s := NewFakeSSH(Scenario{})
	if _, err := s.Run(ctx, "ls"); err == nil {
		t.Error("run zonder verbinding moet falen")
	}
	fp, err := s.HostKeyFingerprint(ctx, "host")
	if err != nil || fp != FakeFingerprint {
		t.Fatalf("vingerafdruk %q %v", fp, err)
	}
	if err := s.Connect(ctx, SSHTarget{Addr: "host", Fingerprint: "SHA256:fout"}); err == nil {
		t.Error("verkeerde vingerafdruk moet falen")
	}
	if err := s.Connect(ctx, SSHTarget{Addr: "host", Fingerprint: fp}); err != nil {
		t.Fatal(err)
	}
	if res, err := s.Run(ctx, "ls"); err != nil || res.ExitCode != 0 {
		t.Errorf("run: %+v %v", res, err)
	}
	bad := NewFakeSSH(Scenario{Fail: map[string]string{StepSSHConnect: "geweigerd"}})
	if err := bad.Connect(ctx, SSHTarget{Fingerprint: fp}); !errors.Is(err, ErrStepFailed) {
		t.Errorf("fout %v", err)
	}
}

func TestLoadScenarioRef(t *testing.T) {
	if sc, err := LoadScenarioRef(""); err != nil || sc.Version != "" {
		t.Errorf("leeg: %+v %v", sc, err)
	}
	if sc, err := LoadScenarioRef("versie-te-oud"); err != nil || sc.Version != "6.4-1" {
		t.Errorf("ingebouwd: %+v %v", sc, err)
	}
	path := filepath.Join(t.TempDir(), "s.json")
	if err := os.WriteFile(path, []byte(`{"version":"7.0"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if sc, err := LoadScenarioRef(path); err != nil || sc.Version != "7.0" {
		t.Errorf("bestand: %+v %v", sc, err)
	}
	if _, err := LoadScenarioRef("bestaat-niet"); !errors.Is(err, ErrScenarioInvalid) {
		t.Errorf("onbekend: %v", err)
	}
	if sc, err := LoadScenarioRef("testdata/versie-te-oud.json"); err != nil || sc.Version != "6.4-1" {
		t.Errorf("testdata: %+v %v", sc, err)
	}
}

func TestNewSet(t *testing.T) {
	set, err := NewSet(AdapterFake, Scenario{}, RealConfig{})
	if err != nil || set.Proxmox == nil || set.SSH == nil {
		t.Fatalf("fake: %+v %v", set, err)
	}
	if _, err := NewSet(AdapterReal, Scenario{}, RealConfig{Address: "h"}); !errors.Is(err, ErrUsage) {
		t.Errorf("real zonder token: %v", err)
	}
	set, err = NewSet(AdapterReal, Scenario{}, RealConfig{Address: "pve.lan", TokenID: "a@pam!b", Secret: "geheim"})
	if err != nil || set.Proxmox.(*RealProxmox).BaseURL != "https://pve.lan:8006" {
		t.Errorf("real: %+v %v", set, err)
	}
}

func TestBaseURL(t *testing.T) {
	cases := map[string]string{
		"pve.lan":          "https://pve.lan:8006",
		"pve.lan:8007":     "https://pve.lan:8007",
		"http://x:1":       "http://x:1",
		"https://pve.lan/": "https://pve.lan/",
	}
	for in, want := range cases {
		if got := baseURL(in); got != want {
			t.Errorf("%q: %q, wil %q", in, got, want)
		}
	}
}
