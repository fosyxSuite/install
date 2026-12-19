package remote

import (
	"context"
	"strings"
	"testing"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/pvelocal"
)

const vmbrOut = "5: vmbr0    inet 10.0.0.2/24 scope global vmbr0\n"

func verifyWith(pve adapters.ExecResult) (error, *FakeConn) {
	s, c := newSys(map[string]adapters.ExecResult{
		"pveversion": pve,
		"vmbr0":      {Stdout: vmbrOut},
	})
	return Verify(context.Background(), s), c
}

func TestVerifyRunsOnTargetHost(t *testing.T) {
	err, c := verifyWith(adapters.ExecResult{Stdout: "pve-manager/9.0.3/abc (running kernel: 6.14)\n"})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, cmd := range c.Cmds {
		if strings.Contains(cmd, "pveversion") && strings.HasPrefix(cmd, "sudo -S") {
			found = true
		}
	}
	if !found {
		t.Fatalf("pveversion niet via de verbinding uitgevoerd: %v", c.Cmds)
	}
	noPasswordInCmds(t, c)

	bad := []adapters.ExecResult{
		{Stdout: "pve-manager/8.4.1/x"},
		{ExitCode: 127, Stderr: "sh: 1: pveversion: command not found " + pw},
	}
	for _, r := range bad {
		err, _ := verifyWith(r)
		if err == nil || !strings.Contains(err.Error(), "pveversion") {
			t.Fatalf("err=%v", err)
		}
		if strings.Contains(err.Error(), pw) {
			t.Fatalf("wachtwoord in fout: %v", err)
		}
	}
}

// netConn is een FakeConn met staat: networking.service is eerst uitgeschakeld en de installatiestaat
// wordt op de nephost bewaard.
type netConn struct {
	*FakeConn
	enabled bool
	state   string
}

func (n *netConn) RunStdin(ctx context.Context, cmd, stdin string) (adapters.ExecResult, error) {
	n.FakeConn.Cmds = append(n.FakeConn.Cmds, cmd)
	n.FakeConn.Stdins = append(n.FakeConn.Stdins, stdin)
	switch {
	case strings.Contains(cmd, "is-enabled"):
		if n.enabled {
			return adapters.ExecResult{Stdout: "enabled\n"}, nil
		}
		return adapters.ExecResult{Stdout: "disabled\n", ExitCode: 1}, nil
	case strings.Contains(cmd, "is-active"):
		if n.enabled {
			return adapters.ExecResult{Stdout: "active\n"}, nil
		}
		return adapters.ExecResult{Stdout: "inactive\n", ExitCode: 3}, nil
	case strings.Contains(cmd, "enable") && strings.Contains(cmd, "--now") && strings.Contains(cmd, "networking.service"):
		n.enabled = true
	case strings.Contains(cmd, pvelocal.StatePath):
		if strings.Contains(cmd, "cat >") {
			n.state = strings.TrimPrefix(stdin, pw+"\n")
			return adapters.ExecResult{}, nil
		}
		return adapters.ExecResult{Stdout: n.state}, nil
	}
	return adapters.ExecResult{}, nil
}

func TestInstallEnablesNetworkingService(t *testing.T) {
	fc := &FakeConn{Fingerprint: "SHA256:x", Password: pw}
	_ = fc.Connect(context.Background(), "h:22", "admin", pw, "SHA256:x")
	n := &netConn{FakeConn: fc,
		state: `{"done":["hosts","repository","upgrade","kernel","reboot","packages"]}`}
	sys := &RemoteSys{Conn: n, Password: pw}

	if err := Install(context.Background(), params2(sys)); err != nil {
		t.Fatal(err)
	}
	all := strings.Join(fc.Cmds, "\n")
	if !strings.Contains(all, "--now") || !strings.Contains(all, "networking.service") || !n.enabled {
		t.Fatalf("enable --now niet uitgevoerd:\n%s", all)
	}
	en, err := sys.Run(context.Background(), pvelocal.Cmd{Name: "systemctl", Args: []string{"is-enabled", "networking.service"}})
	if err != nil || strings.TrimSpace(en) != "enabled" {
		t.Fatalf("is-enabled=%q err=%v", en, err)
	}
	ac, err := sys.Run(context.Background(), pvelocal.Cmd{Name: "systemctl", Args: []string{"is-active", "networking.service"}})
	if err != nil || strings.TrimSpace(ac) != "active" {
		t.Fatalf("is-active=%q err=%v", ac, err)
	}
	noPasswordInCmds(t, fc)
}

func params2(sys pvelocal.Sys) InstallParams {
	p := params(&memSys{}, func(context.Context) error { return nil })
	p.Sys = sys
	return p
}
