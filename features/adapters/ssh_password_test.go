package adapters

import (
	"context"
	"strings"
	"testing"
)

func TestConnectPasswordUnreachableNeverShowsPassword(t *testing.T) {
	s := NewRealSSH()
	err := s.ConnectPassword(context.Background(), "127.0.0.1:1", "admin", "geheim-ww", "SHA256:abc")
	if err == nil {
		t.Fatal("verwacht fout")
	}
	if strings.Contains(err.Error(), "geheim-ww") || !strings.Contains(err.Error(), "127.0.0.1:1") {
		t.Fatalf("err=%v", err)
	}
}

func TestConnectPasswordNeedsFingerprint(t *testing.T) {
	err := NewRealSSH().ConnectPassword(context.Background(), "127.0.0.1:1", "admin", "geheim-ww", "")
	if err == nil || !strings.Contains(err.Error(), "vingerafdruk") || strings.Contains(err.Error(), "geheim-ww") {
		t.Fatalf("err=%v", err)
	}
}

func TestRunStdinNotConnected(t *testing.T) {
	if _, err := NewRealSSH().RunStdin(context.Background(), "true", "x"); err == nil {
		t.Fatal("verwacht 'niet verbonden'")
	}
}

func TestNewSetWithSSHFakeIgnoresClient(t *testing.T) {
	custom := NewFakeSSH(Scenario{})
	set, err := NewSetWithSSH(AdapterFake, Scenario{}, RealConfig{}, custom)
	if err != nil || set.SSH == SSHClient(custom) {
		t.Fatalf("set=%+v err=%v", set, err)
	}
}
