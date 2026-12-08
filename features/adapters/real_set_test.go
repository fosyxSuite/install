package adapters

import (
	"context"
	"strings"
	"testing"
)

func TestNewSetSSHWithoutTargetIsNewSet(t *testing.T) {
	rc := RealConfig{Address: "127.0.0.1:1", TokenID: "root@pam!x", Secret: "s"}
	set, err := NewSetSSH(AdapterReal, Scenario{}, rc, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := set.SSH.(*RealSSH); !ok {
		t.Fatalf("SSH is %T, wil *RealSSH", set.SSH)
	}
}

func TestNewSetSSHKeepsUsageError(t *testing.T) {
	_, err := NewSetSSH(AdapterReal, Scenario{}, RealConfig{}, &SSHTarget{Addr: "h:22"})
	if err == nil || !strings.Contains(err.Error(), EnvToken) {
		t.Fatalf("err=%v", err)
	}
}

func TestNewSetSSHFakeIgnoresTarget(t *testing.T) {
	set, err := NewSetSSH(AdapterFake, Scenario{}, RealConfig{}, &SSHTarget{Addr: "h:22"})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := set.SSH.(*FakeSSH); !ok {
		t.Fatalf("SSH is %T", set.SSH)
	}
}

func TestLazySSHUnreachableFailsReadablyWithoutKey(t *testing.T) {
	rc := RealConfig{Address: "127.0.0.1:1", TokenID: "root@pam!x", Secret: "s"}
	set, err := NewSetSSH(AdapterReal, Scenario{}, rc, &SSHTarget{
		Addr: "127.0.0.1:1", User: "root", PrivateKeyPEM: []byte("GEHEIME-SLEUTEL"), Fingerprint: "SHA256:x"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = set.SSH.Run(context.Background(), "true")
	if err == nil || !strings.Contains(err.Error(), "SSH") || strings.Contains(err.Error(), "GEHEIME-SLEUTEL") {
		t.Fatalf("err=%v", err)
	}
}
