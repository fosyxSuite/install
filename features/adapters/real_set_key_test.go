package adapters

import (
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"
)

func TestEphemeralKeyIsParsableBySSH(t *testing.T) {
	pem, err := ephemeralKeyPEM()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ssh.ParsePrivateKey(pem); err != nil {
		t.Fatalf("sleutel niet bruikbaar: %v", err)
	}
}

func TestNewSetSSHWithoutKeyStillBuildsRealSet(t *testing.T) {
	rc := RealConfig{Address: "127.0.0.1:1", TokenID: "root@pam!x", Secret: "s"}
	set, err := NewSetSSH(AdapterReal, Scenario{}, rc, &SSHTarget{Addr: "127.0.0.1:1", User: "root", Fingerprint: "SHA256:x"})
	if err != nil || set.Proxmox == nil || set.SSH == nil {
		t.Fatalf("set=%+v err=%v", set, err)
	}
	l, ok := set.SSH.(*lazySSH)
	if !ok || len(l.target.PrivateKeyPEM) == 0 {
		t.Fatal("verwacht een tijdelijke sleutel in het SSH-doel")
	}
	if strings.Contains(redactTarget("x"+string(l.target.PrivateKeyPEM), l.target), "PRIVATE KEY") {
		t.Fatal("sleutel niet gemaskeerd")
	}
}
