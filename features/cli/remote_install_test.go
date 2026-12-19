package cli

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/remote"
	"fosyxinstaller/features/state"
)

const (
	remotePW = "geheim-ww"
	remoteFP = "SHA256:abcDEFabcDEFabcDEFabcDEFabcDEFabcDEFabcDEF0"
)

// Hersteld: remote.Verify draait na de installatie `pveversion` en `ip ... vmbr0`; de nepverbinding gaf daarvoor lege uitvoer, nu een geldige Proxmox 9-uitkomst.
func goodRemoteConn() *remote.FakeConn {
	return &remote.FakeConn{Fingerprint: remoteFP, Password: remotePW,
		Responses: map[string]adapters.ExecResult{
			"cat /etc/os-release": {Stdout: "ID=debian\nVERSION_ID=\"13\"\n"},
			"pveversion":          {Stdout: "pve-manager/9.0.3/abc (running kernel: 6.14)\n"},
			"vmbr0":               {Stdout: "4: vmbr0    inet 192.168.1.5/24 brd 192.168.1.255 scope global vmbr0\\       valid_lft forever preferred_lft forever\n"},
		}}
}

// remoteSetup zet een machine zonder Debian 13 neer en vervangt de installatiestappen door tellers.
func remoteSetup(t *testing.T, conn *remote.FakeConn) (outS, errS *strings.Builder, installs, cores *int, run func(in string) int) {
	t.Helper()
	t.Setenv("DATA_DIR", t.TempDir())
	o, e, out, _ := gateSetup(t, "ID=ubuntu\nVERSION_ID=\"24.04\"\n", true)
	oc, oi, ok, oclock := remoteConnFor, remoteInstall, remoteCore, remoteClock
	t.Cleanup(func() { remoteConnFor, remoteInstall, remoteCore, remoteClock = oc, oi, ok, oclock })
	i, c := 0, 0
	remoteConnFor = func(string, adapters.Scenario) remote.Conn { return conn }
	remoteInstall = func(context.Context, remote.InstallParams) error { i++; return nil }
	remoteCore = func(context.Context, remote.Conn, remote.Target, string, output) int { c++; return 0 }
	remoteClock = remote.Clock{Now: time.Now, Sleep: func(time.Duration) {}}
	outS, errS = new(strings.Builder), new(strings.Builder)
	run = func(in string) int {
		code := runRemoteGate(strings.NewReader(in), adapters.GlobalOptions{Adapter: adapters.AdapterFake}, out)
		outS.WriteString(o.String())
		errS.WriteString(e.String())
		return code
	}
	return outS, errS, &i, &c, run
}

func TestRemoteHappyPathNeverShowsPassword(t *testing.T) {
	conn := goodRemoteConn()
	o, e, installs, cores, run := remoteSetup(t, conn)
	code := run("admin@servername\n" + remotePW + "\nyes\n")
	if code != 0 || *installs != 1 || *cores != 1 {
		t.Fatalf("code=%d installs=%d cores=%d err=%s", code, *installs, *cores, e)
	}
	if !strings.Contains(o.String(), "Debian 13") || !strings.Contains(o.String(), remoteFP) {
		t.Fatalf("uitleg of vingerafdruk ontbreekt: %s", o)
	}
	for _, s := range []string{o.String(), e.String(), strings.Join(conn.Cmds, "\n")} {
		if strings.Contains(s, remotePW) {
			t.Fatalf("wachtwoord zichtbaar in %q", s)
		}
	}
	for _, in := range conn.Stdins {
		if strings.HasPrefix(in, "sudo") {
			t.Fatal("stdin hoort alleen het wachtwoord en data te bevatten")
		}
	}
}

func TestRemoteInvalidConnStringAsksAgainAndDefaultsPort(t *testing.T) {
	conn := goodRemoteConn()
	o, _, _, _, run := remoteSetup(t, conn)
	code := run("\nadmin\nadmin@h:abc\nadmin@h:70000\nadmin@servername\n" + remotePW + "\nyes\n")
	if code != 0 || strings.Count(o.String(), "user@host of user@host:poort") < 4 {
		t.Fatalf("code=%d out=%s", code, o)
	}
}

func TestRemoteNoSudoStopsWithoutChanges(t *testing.T) {
	conn := goodRemoteConn()
	conn.Responses["sudo -S -p '' -v"] = adapters.ExecResult{ExitCode: 1, Stderr: "admin is not in the sudoers file"}
	_, e, installs, _, run := remoteSetup(t, conn)
	code := run("admin@servername\n" + remotePW + "\nyes\n")
	want := "gebruiker admin mag geen sudo uitvoeren op servername; voeg hem toe aan de groep sudo"
	if code != 1 || !strings.Contains(e.String(), want) || *installs != 0 {
		t.Fatalf("code=%d err=%s installs=%d", code, e, *installs)
	}
	for _, c := range conn.Cmds {
		if strings.Contains(c, "apt") {
			t.Fatalf("wijziging op doelhost: %s", c)
		}
	}
}

func TestRemoteNotDebian13StopsWithFoundVersion(t *testing.T) {
	conn := goodRemoteConn()
	conn.Responses["cat /etc/os-release"] = adapters.ExecResult{Stdout: "ID=debian\nVERSION_ID=\"12\"\n"}
	_, e, installs, _, run := remoteSetup(t, conn)
	code := run("admin@servername\n" + remotePW + "\nyes\n")
	if code != 1 || !strings.Contains(e.String(), "Debian 13") || !strings.Contains(e.String(), "debian 12") || *installs != 0 {
		t.Fatalf("code=%d err=%s", code, e)
	}
}

func TestRemoteNoAtFingerprintStopsWithExitZero(t *testing.T) {
	conn := goodRemoteConn()
	_, _, installs, _, run := remoteSetup(t, conn)
	code := run("admin@servername\n" + remotePW + "\nno\n")
	if code != 0 || conn.Connects != 0 || *installs != 0 {
		t.Fatalf("code=%d connects=%d installs=%d", code, conn.Connects, *installs)
	}
}

func TestRemoteWrongPasswordNamesHostPortAndCause(t *testing.T) {
	conn := goodRemoteConn()
	_, e, installs, _, run := remoteSetup(t, conn)
	code := run("admin@servername\nfout-ww\nyes\n")
	for _, p := range []string{"servername", "22", "verkeerd wachtwoord"} {
		if !strings.Contains(e.String(), p) {
			t.Errorf("%q ontbreekt in %q", p, e)
		}
	}
	if code != 1 || *installs != 0 || strings.Contains(e.String(), "fout-ww") {
		t.Fatalf("code=%d err=%s", code, e)
	}
}

func TestRemoteChangedHostKeyIsRefused(t *testing.T) {
	conn := goodRemoteConn()
	_, e, installs, _, run := remoteSetup(t, conn)
	dbPath, err := state.ResolveDBPath(os.Getenv)
	if err != nil {
		t.Fatal(err)
	}
	if err := saveRemoteHostKey(context.Background(), dbPath, "servername", "SHA256:AnderAnderAnderAnderAnderAnderAnderAnder00"); err != nil {
		t.Fatal(err)
	}
	code := run("admin@servername\n" + remotePW + "\nyes\n")
	if code != 1 || conn.Connects != 0 || *installs != 0 || !strings.Contains(e.String(), "servername") {
		t.Fatalf("code=%d connects=%d err=%s", code, conn.Connects, e)
	}
}

func TestRemoteUnreachableHostExitsOneWithoutChanges(t *testing.T) {
	conn := goodRemoteConn()
	conn.ConnectErr = context.DeadlineExceeded
	_, e, installs, _, run := remoteSetup(t, conn)
	code := run("admin@servername:2222\n" + remotePW + "\n")
	if code != 1 || !strings.Contains(e.String(), "servername:2222") || !strings.Contains(e.String(), "time-out") || *installs != 0 {
		t.Fatalf("code=%d err=%s", code, e)
	}
}
