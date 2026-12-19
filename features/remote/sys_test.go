package remote

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/pvelocal"
)

const pw = "hunter2"

func newSys(resp map[string]adapters.ExecResult) (*RemoteSys, *FakeConn) {
	c := &FakeConn{Fingerprint: "SHA256:x", Password: pw, Responses: resp}
	_ = c.Connect(context.Background(), "h:22", "admin", pw, "SHA256:x")
	return &RemoteSys{Conn: c, Password: pw}, c
}

func noPasswordInCmds(t *testing.T, c *FakeConn) {
	t.Helper()
	for _, cmd := range c.Cmds {
		if strings.Contains(cmd, pw) {
			t.Fatalf("wachtwoord in opdracht: %s", cmd)
		}
	}
	for _, in := range c.Stdins {
		if !strings.HasPrefix(in, pw+"\n") {
			t.Fatalf("wachtwoord niet als eerste stdin-regel: %q", in)
		}
	}
}

func TestRunUsesSudoAndPasswordOnlyViaStdin(t *testing.T) {
	s, c := newSys(nil)
	_, err := s.Run(context.Background(), pvelocal.Cmd{Name: "apt-get", Args: []string{"-y", "full-upgrade"},
		Env: map[string]string{"DEBIAN_FRONTEND": "noninteractive"}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(c.Cmds[0], "sudo -S -p '' sh -c ") || !strings.Contains(c.Cmds[0], "full-upgrade") ||
		!strings.Contains(c.Cmds[0], "DEBIAN_FRONTEND=noninteractive") {
		t.Fatalf("cmd=%s", c.Cmds[0])
	}
	noPasswordInCmds(t, c)
}

func TestRunPassesStdinAfterPassword(t *testing.T) {
	s, c := newSys(nil)
	if _, err := s.Run(context.Background(), pvelocal.Cmd{Name: "debconf-set-selections", Stdin: "x y\n"}); err != nil {
		t.Fatal(err)
	}
	if c.Stdins[0] != pw+"\nx y\n" {
		t.Fatalf("stdin=%q", c.Stdins[0])
	}
}

func TestRunFailureShowsLastLineWithoutPassword(t *testing.T) {
	s, _ := newSys(map[string]adapters.ExecResult{"badcmd": {ExitCode: 100, Stderr: "E: boom\nE: laatste fout " + pw + "\n"}})
	_, err := s.Run(context.Background(), pvelocal.Cmd{Name: "badcmd"})
	if err == nil || !strings.Contains(err.Error(), "laatste fout") || strings.Contains(err.Error(), pw) {
		t.Fatalf("err=%v", err)
	}
}

func TestWriteFileSendsDataViaStdin(t *testing.T) {
	s, c := newSys(nil)
	if err := s.WriteFile("/etc/hosts", []byte("DATA"), 0o644); err != nil {
		t.Fatal(err)
	}
	if c.Stdins[0] != pw+"\nDATA" || !strings.Contains(c.Cmds[0], "/etc/hosts") || !strings.Contains(c.Cmds[0], "chmod 644") {
		t.Fatalf("cmd=%s stdin=%q", c.Cmds[0], c.Stdins[0])
	}
	noPasswordInCmds(t, c)
}

func TestReadFileMissingIsNotExist(t *testing.T) {
	s, _ := newSys(map[string]adapters.ExecResult{"exit 44": {ExitCode: 44}})
	if _, err := s.ReadFile("/nope"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("err=%v", err)
	}
	s2, _ := newSys(map[string]adapters.ExecResult{"cat": {Stdout: "inhoud"}})
	b, err := s2.ReadFile("/x")
	if err != nil || string(b) != "inhoud" {
		t.Fatalf("b=%q err=%v", b, err)
	}
}

func TestRemoveUsesRmF(t *testing.T) {
	s, c := newSys(nil)
	if err := s.Remove("/tmp/x"); err != nil || !strings.Contains(c.Cmds[0], "rm -f") {
		t.Fatalf("err=%v cmd=%v", err, c.Cmds)
	}
}

func TestDownload(t *testing.T) {
	s, _ := newSys(map[string]adapters.ExecResult{"curl": {Stdout: "abc"}})
	b, err := s.Download(context.Background(), "https://example.org/k")
	if err != nil || string(b) != "abc" {
		t.Fatalf("b=%q err=%v", b, err)
	}
	f, _ := newSys(map[string]adapters.ExecResult{"curl": {ExitCode: 22, Stderr: "curl: (22) 404"}})
	if _, err := f.Download(context.Background(), "https://example.org/k"); err == nil || !strings.Contains(err.Error(), "download") {
		t.Fatalf("err=%v", err)
	}
}

func TestRebootIsBackgrounded(t *testing.T) {
	s, c := newSys(nil)
	if err := s.Reboot(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(c.Cmds[0], "systemctl reboot") || !strings.Contains(c.Cmds[0], "&") {
		t.Fatalf("cmd=%s", c.Cmds[0])
	}
}

func TestPasswordNeverPrinted(t *testing.T) {
	s, _ := newSys(nil)
	ss := &SudoSSH{Conn: s.Conn, Password: pw}
	for _, v := range []string{fmt.Sprintf("%v %+v %#v %s", s, *s, *s, s), fmt.Sprintf("%v %+v %#v", ss, *ss, *ss)} {
		if strings.Contains(v, pw) {
			t.Fatalf("wachtwoord zichtbaar: %s", v)
		}
	}
}

func TestSudoSSHRunsWithSudoAndStdin(t *testing.T) {
	_, c := newSys(nil)
	ss := &SudoSSH{Conn: c, Password: pw}
	if _, err := ss.Run(context.Background(), "pveum user token list"); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(c.Cmds[0], "sudo -S") || c.Stdins[0] != pw+"\n" {
		t.Fatalf("cmd=%s stdin=%q", c.Cmds[0], c.Stdins[0])
	}
}
