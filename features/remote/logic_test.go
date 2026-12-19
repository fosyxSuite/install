package remote

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"fosyxinstaller/features/adapters"
)

func TestParseConnString(t *testing.T) {
	good := map[string]Target{
		"admin@servername":      {"admin", "servername", 22},
		" admin@servername ":    {"admin", "servername", 22},
		"admin@servername:2222": {"admin", "servername", 2222},
		"root@10.0.0.5:65535":   {"root", "10.0.0.5", 65535},
		"a@b:1":                 {"a", "b", 1},
	}
	for in, want := range good {
		got, err := ParseConnString(in)
		if err != nil || got != want {
			t.Errorf("%q: got %+v err=%v, want %+v", in, got, err, want)
		}
	}
	bad := []string{"", "adminhost", "@host", "admin@", "admin@host:abc", "admin@host:0",
		"admin@host:65536", "admin@host:", "a@b@c", "admin@ho st", "admin@[::1]:22", "admin@::1"}
	for _, in := range bad {
		if _, err := ParseConnString(in); !errors.Is(err, ErrConnFormat) {
			t.Errorf("%q: verwacht ErrConnFormat, kreeg %v", in, err)
		}
	}
	if !strings.Contains(ErrConnFormat.Error(), "user@host of user@host:poort") {
		t.Fatal("meldingstekst klopt niet")
	}
}

func TestClassifySudoCheck(t *testing.T) {
	tg := Target{User: "admin", Host: "servername", Port: 22}
	if err := ClassifySudoCheck(adapters.ExecResult{}, nil, tg); err != nil {
		t.Fatal(err)
	}
	err := ClassifySudoCheck(adapters.ExecResult{ExitCode: 1, Stderr: "not in sudoers"}, nil, tg)
	want := "gebruiker admin mag geen sudo uitvoeren op servername; voeg hem toe aan de groep sudo"
	if err == nil || err.Error() != want {
		t.Fatalf("got %v", err)
	}
	boom := errors.New("verbroken")
	if err := ClassifySudoCheck(adapters.ExecResult{}, boom, tg); !errors.Is(err, boom) {
		t.Fatalf("got %v", err)
	}
}

func TestCheckTargetDebian13(t *testing.T) {
	ok := []string{"ID=debian\nVERSION_ID=\"13\"\n", "ID=debian\nVERSION_ID=\"13.1\"\n", "ID=debian\nVERSION_CODENAME=trixie\n"}
	for _, s := range ok {
		if err := CheckTargetDebian13(s); err != nil {
			t.Errorf("%q: %v", s, err)
		}
	}
	cases := map[string][]string{
		"ID=debian\nVERSION_ID=\"12\"\n":    {"Debian 13", "debian 12"},
		"ID=ubuntu\nVERSION_ID=\"24.04\"\n": {"Debian 13", "ubuntu 24.04"},
		"":                                  {"Debian 13", "onbekend"},
	}
	for in, parts := range cases {
		err := CheckTargetDebian13(in)
		if err == nil {
			t.Fatalf("%q: verwacht fout", in)
		}
		for _, p := range parts {
			if !strings.Contains(err.Error(), p) {
				t.Errorf("%q: %q ontbreekt in %q", in, p, err)
			}
		}
	}
}

func TestExplainConnectError(t *testing.T) {
	tg := Target{User: "admin", Host: "servername", Port: 2222}
	cases := map[string]string{
		"dial tcp 1.2.3.4:2222: i/o timeout":                    "time-out",
		"dial tcp 1.2.3.4:2222: connect: connection refused":    "geweigerd",
		"ssh: unable to authenticate, attempted methods [none]": "verkeerd wachtwoord",
		"dial tcp: lookup servername: no such host":             "host niet gevonden",
		"iets anders": "iets anders",
	}
	for in, cause := range cases {
		got := ExplainConnectError(errors.New(in), tg)
		if !strings.Contains(got, "servername:2222") || !strings.Contains(got, cause) {
			t.Errorf("%q -> %q", in, got)
		}
	}
	if got := ExplainConnectError(context.DeadlineExceeded, tg); !strings.Contains(got, "time-out") {
		t.Errorf("deadline -> %q", got)
	}
}

type fakeClock struct{ now time.Time }

func (c *fakeClock) clock() Clock {
	return Clock{Now: func() time.Time { return c.now }, Sleep: func(d time.Duration) { c.now = c.now.Add(d) }}
}

func TestWaitForSSHSucceedsAfterRetries(t *testing.T) {
	fc := &fakeClock{now: time.Unix(0, 0)}
	n := 0
	try := func(context.Context) error {
		n++
		if n < 4 {
			return errors.New("refused")
		}
		return nil
	}
	if err := WaitForSSH(context.Background(), try, fc.clock(), 10*time.Minute, 5*time.Second); err != nil || n != 4 {
		t.Fatalf("err=%v n=%d", err, n)
	}
}

func TestWaitForSSHGivesUpAfterTimeout(t *testing.T) {
	fc := &fakeClock{now: time.Unix(0, 0)}
	try := func(context.Context) error { return errors.New("connection refused") }
	err := WaitForSSH(context.Background(), try, fc.clock(), 10*time.Minute, 5*time.Second)
	if err == nil || !strings.Contains(err.Error(), "10m0s") || !strings.Contains(err.Error(), "connection refused") {
		t.Fatalf("got %v", err)
	}
	if fc.now.Sub(time.Unix(0, 0)) < 10*time.Minute {
		t.Fatalf("te vroeg opgegeven: %v", fc.now)
	}
}

func TestCheckPveVersion(t *testing.T) {
	if err := CheckPveVersion("pve-manager/9.0.3/abcdef (running kernel: 6.14.8-2-pve)\n"); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"pve-manager/8.4.1/xyz", "", "pve-manager/90.1/x"} {
		if CheckPveVersion(s) == nil {
			t.Errorf("%q moet falen", s)
		}
	}
}

func TestCheckVmbr0IPv4(t *testing.T) {
	if err := CheckVmbr0IPv4("5: vmbr0    inet 192.168.1.10/24 brd 192.168.1.255 scope global vmbr0\n"); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"", "5: vmbr0    inet6 fe80::1/64 scope link\n"} {
		err := CheckVmbr0IPv4(s)
		if err == nil || !strings.Contains(err.Error(), "vmbr0 heeft geen IPv4-adres") {
			t.Errorf("%q: %v", s, err)
		}
	}
}

func TestSudoHelpers(t *testing.T) {
	if got := SudoCommand("echo 'a'"); got != `sudo -S -p '' sh -c 'echo '\''a'\'''` {
		t.Fatalf("got %s", got)
	}
	if SudoStdin("pw", "x") != "pw\nx" {
		t.Fatal("stdin")
	}
	if strings.Contains(RedactPassword("fout pw erin", "pw"), "pw") {
		t.Fatal("niet geredigeerd")
	}
}
