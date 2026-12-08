package adapters

import (
	"context"
	"testing"
)

func TestNewSSHFakeShowsDefaultKey(t *testing.T) {
	fp, err := NewSSH(AdapterFake, Scenario{}).HostKeyFingerprint(context.Background(), "pve1")
	if err != nil || fp != FakeFingerprint {
		t.Errorf("fp = %q, %v", fp, err)
	}
}

func TestNewSSHUsesScenarioHostKey(t *testing.T) {
	ctx := context.Background()
	ssh := NewSSH(AdapterFake, Scenario{HostKey: "SHA256:juist"})
	fp, err := ssh.HostKeyFingerprint(ctx, "pve1")
	if err != nil || fp != "SHA256:juist" {
		t.Fatalf("fp = %q, %v", fp, err)
	}
	if err := ssh.Connect(ctx, SSHTarget{Addr: "pve1", Fingerprint: FakeFingerprint}); err == nil {
		t.Error("andere sleutel had geweigerd moeten worden")
	}
	if err := ssh.Connect(ctx, SSHTarget{Addr: "pve1", Fingerprint: "SHA256:juist"}); err != nil {
		t.Errorf("juiste sleutel geweigerd: %v", err)
	}
}

func TestChangedKeyScenario(t *testing.T) {
	sc, err := LoadScenarioRef("sleutel-gewijzigd")
	if err != nil || sc.HostKey != ChangedFingerprint || sc.HostKey == FakeFingerprint {
		t.Fatalf("scenario = %+v, %v", sc, err)
	}
}

func TestNewSSHRealIsRealSSH(t *testing.T) {
	if _, ok := NewSSH(AdapterReal, Scenario{}).(*RealSSH); !ok {
		t.Error("real moet RealSSH geven")
	}
}

func TestScenarioFileAcceptsHostKey(t *testing.T) {
	sc, err := ParseScenario([]byte(`{"host_key":"SHA256:juist"}`))
	if err != nil || sc.HostKey != "SHA256:juist" {
		t.Errorf("scenario = %+v, %v", sc, err)
	}
}
