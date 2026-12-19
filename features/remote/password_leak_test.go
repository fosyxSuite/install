package remote

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fosyxinstaller/features/adapters"
)

const leakSecret = "Geheim123!"

// leakyConn geeft het wachtwoord terug in zijn foutmelding, om de afscherming te toetsen.
type leakyConn struct{ FakeConn }

func (l *leakyConn) RunStdin(ctx context.Context, cmd, stdin string) (adapters.ExecResult, error) {
	return adapters.ExecResult{}, errors.New("verbinding verbroken met " + leakSecret)
}

func newLeakFake() *FakeConn {
	return &FakeConn{Fingerprint: "SHA256:x", Password: leakSecret,
		Responses: map[string]adapters.ExecResult{"cat /etc/os-release": {Stdout: "ID=debian\nVERSION_ID=\"13\"\n"}}}
}

func TestRemotePasswordNeverLeaks(t *testing.T) {
	conn := newLeakFake()
	s := &SudoSSH{Conn: conn, Password: leakSecret}
	ctx := context.Background()
	if err := s.Connect(ctx, adapters.SSHTarget{Addr: "h:22", User: "admin", Fingerprint: "SHA256:x"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Run(ctx, "cat /etc/os-release"); err != nil {
		t.Fatal(err)
	}
	for _, c := range conn.Cmds {
		if strings.Contains(c, leakSecret) {
			t.Errorf("wachtwoord in commando %q", c)
		}
	}
	for _, shown := range []string{s.String(), (&RemoteSys{}).String()} {
		if strings.Contains(shown, leakSecret) {
			t.Errorf("wachtwoord in tekstweergave %q", shown)
		}
	}
	// Mislukte verbinding: de fout bevat het wachtwoord niet.
	bad := newLeakFake()
	bad.ConnectErr = errors.New("dial tcp: refused")
	err := (&SudoSSH{Conn: bad, Password: leakSecret}).Connect(ctx, adapters.SSHTarget{Addr: "h:22", User: "a", Fingerprint: "SHA256:x"})
	if err == nil || strings.Contains(err.Error(), leakSecret) {
		t.Errorf("fout bij verbinding: %v", err)
	}
	// Fout tijdens uitvoeren: het wachtwoord wordt afgeschermd.
	ls := &SudoSSH{Conn: &leakyConn{}, Password: leakSecret}
	if _, err := ls.Run(ctx, "pveversion"); err == nil || strings.Contains(err.Error(), leakSecret) {
		t.Errorf("fout bij uitvoeren: %v", err)
	}
}

func TestRemotePasswordNotStored(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DATA_DIR", dir)
	conn := newLeakFake()
	s := &SudoSSH{Conn: conn, Password: leakSecret}
	ctx := context.Background()
	if err := s.Connect(ctx, adapters.SSHTarget{Addr: "h:22", User: "admin", Fingerprint: "SHA256:x"}); err != nil {
		t.Fatal(err)
	}
	_, _ = s.Run(ctx, "cat /etc/os-release")
	_ = s.Close()
	needles := []string{leakSecret,
		base64.StdEncoding.EncodeToString([]byte(leakSecret)),
		base64.RawStdEncoding.EncodeToString([]byte(leakSecret)),
		hex.EncodeToString([]byte(leakSecret))}
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		data, _ := os.ReadFile(p)
		for _, n := range needles {
			if strings.Contains(string(data), n) {
				t.Errorf("%s bevat het wachtwoord (%q)", p, n)
			}
		}
		return nil
	})
}
