package cli

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const remoteSecret = "Geheim123!"

// De remote-installatie met een SSH-wachtwoord laat dat wachtwoord nergens achter:
// niet in uitvoer, fouten, commando-argumenten of bestanden in de datamap.
func TestRemoteSSHPasswordLeavesNoTraceAnywhere(t *testing.T) {
	conn := goodRemoteConn()
	conn.Password = remoteSecret
	o, e, installs, _, run := remoteSetup(t, conn)
	code := run("admin@servername\n" + remoteSecret + "\nyes\n")
	if code != 0 || *installs != 1 {
		t.Fatalf("code=%d installs=%d err=%s", code, *installs, e)
	}
	for name, s := range map[string]string{
		"stdout": o.String(), "stderr": e.String(), "commando's": strings.Join(conn.Cmds, "\n"),
	} {
		if strings.Contains(s, remoteSecret) {
			t.Errorf("wachtwoord zichtbaar in %s", name)
		}
	}
	dir := os.Getenv("DATA_DIR")
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if data, rerr := os.ReadFile(p); rerr == nil && strings.Contains(string(data), remoteSecret) {
			t.Errorf("%s bevat het wachtwoord", p)
		}
		return nil
	})
}

func TestRemoteWrongSSHPasswordErrorHidesTypedPassword(t *testing.T) {
	conn := goodRemoteConn()
	_, e, _, _, run := remoteSetup(t, conn)
	code := run("admin@servername\n" + remoteSecret + "\nyes\n")
	if code != 1 || strings.Contains(e.String(), remoteSecret) {
		t.Fatalf("code=%d err=%s", code, e)
	}
}
