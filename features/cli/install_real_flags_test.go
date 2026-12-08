package cli

import (
	"errors"
	"flag"
	"strings"
	"testing"
)

func TestJoinAddress(t *testing.T) {
	cases := []struct{ addr, port, want string }{
		{"127.0.0.1", "8443", "127.0.0.1:8443"},
		{"127.0.0.1", "", "127.0.0.1"},
		{"https://h:1", "9", "https://h:1"},
		{"h:5", "9", "h:5"},
		{"", "9", ""},
	}
	for _, c := range cases {
		if got := joinAddress(c.addr, c.port); got != c.want {
			t.Errorf("joinAddress(%q,%q)=%q, want %q", c.addr, c.port, got, c.want)
		}
	}
}

func TestSSHAddrFor(t *testing.T) {
	cases := []struct{ addr, explicit, want string }{
		{"https://127.0.0.1:8006", "", "127.0.0.1:22"},
		{"10.0.0.5:8006", "", "10.0.0.5:22"},
		{"pve1", "", "pve1:22"},
		{"x", "127.0.0.1:2222", "127.0.0.1:2222"},
	}
	for _, c := range cases {
		if got := sshAddrFor(c.addr, c.explicit); got != c.want {
			t.Errorf("sshAddrFor(%q,%q)=%q, want %q", c.addr, c.explicit, got, c.want)
		}
	}
}

func parseReal(t *testing.T, args ...string) realFlags {
	t.Helper()
	fs := flag.NewFlagSet("x", flag.ContinueOnError)
	rf := addRealFlags(fs)
	if err := fs.Parse(args); err != nil {
		t.Fatal(err)
	}
	return rf
}

func envOf(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func readOf(files map[string]string) func(string) ([]byte, error) {
	return func(p string) ([]byte, error) {
		if v, ok := files[p]; ok {
			return []byte(v), nil
		}
		return nil, errors.New("open " + p + ": geen bestand")
	}
}

func TestResolveAddressAndFallback(t *testing.T) {
	rf := parseReal(t, "--address", "127.0.0.1", "--port", "8443")
	ro, err := rf.resolve(envOf(nil), readOf(nil), "pve1")
	if err != nil || ro.Address != "127.0.0.1:8443" || ro.SSH != nil {
		t.Fatalf("ro=%+v err=%v", ro, err)
	}
	ro, err = parseReal(t).resolve(envOf(nil), readOf(nil), "pve1")
	if err != nil || ro.Address != "pve1" {
		t.Fatalf("fallback: ro=%+v err=%v", ro, err)
	}
}

func TestResolveSSHFromFlagsAndEnvFlagWins(t *testing.T) {
	files := map[string]string{"/k": "PEMDATA", "/e": "ENVPEM"}
	rf := parseReal(t, "--address", "h", "--ssh-key", "/k", "--ssh-fingerprint", "SHA256:abc", "--ssh-address", "h:2222")
	ro, err := rf.resolve(envOf(map[string]string{"FOSYX_SSH_KEY": "/e"}), readOf(files), "")
	if err != nil || ro.SSH == nil {
		t.Fatalf("ro=%+v err=%v", ro, err)
	}
	s := ro.SSH
	if string(s.PrivateKeyPEM) != "PEMDATA" || s.User != "root" || s.Addr != "h:2222" || s.Fingerprint != "SHA256:abc" {
		t.Fatalf("target=%+v", s)
	}
	env := map[string]string{"FOSYX_SSH_KEY": "/e", "FOSYX_SSH_FINGERPRINT": "SHA256:env", "FOSYX_SSH_ADDRESS": "e:22"}
	ro, err = parseReal(t, "--address", "h").resolve(envOf(env), readOf(files), "")
	if err != nil || ro.SSH == nil || string(ro.SSH.PrivateKeyPEM) != "ENVPEM" || ro.SSH.Fingerprint != "SHA256:env" || ro.SSH.Addr != "e:22" {
		t.Fatalf("env: ro=%+v err=%v", ro, err)
	}
}

func TestResolveSSHErrors(t *testing.T) {
	_, err := parseReal(t, "--ssh-key", "/nee", "--ssh-fingerprint", "SHA256:a").resolve(envOf(nil), readOf(nil), "h")
	if err == nil || !strings.Contains(err.Error(), "SSH-sleutel") {
		t.Fatalf("onleesbaar: %v", err)
	}
	_, err = parseReal(t, "--ssh-key", "/k").resolve(envOf(nil), readOf(map[string]string{"/k": "GEHEIM-PEM"}), "h")
	if err == nil || !strings.Contains(err.Error(), "--ssh-fingerprint") || strings.Contains(err.Error(), "GEHEIM-PEM") {
		t.Fatalf("zonder vingerafdruk: %v", err)
	}
}
