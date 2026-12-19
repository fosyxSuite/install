package remote

import (
	"context"
	"errors"
	"sort"
	"strings"

	"fosyxinstaller/features/adapters"
)

// RealConn gebruikt adapters.RealSSH met wachtwoord.
type RealConn struct{ ssh *adapters.RealSSH }

func (c *RealConn) HostKeyFingerprint(ctx context.Context, addr string) (string, error) {
	return c.ssh.HostKeyFingerprint(ctx, addr)
}

func (c *RealConn) Connect(ctx context.Context, addr, user, password, fingerprint string) error {
	return c.ssh.ConnectPassword(ctx, addr, user, password, fingerprint)
}

func (c *RealConn) RunStdin(ctx context.Context, cmd, stdin string) (adapters.ExecResult, error) {
	return c.ssh.RunStdin(ctx, cmd, stdin)
}

func (c *RealConn) Close() error { return c.ssh.Close() }

// NewConn geeft bij de nepadapter een FakeConn (elke login lukt, Debian 13, vingerafdruk adapters.FakeFingerprint)
// en anders een RealConn.
func NewConn(kind string) Conn {
	if kind != adapters.AdapterFake {
		return &RealConn{ssh: adapters.NewRealSSH()}
	}
	return &FakeConn{
		Fingerprint: adapters.FakeFingerprint,
		AnyPassword: true,
		Responses: map[string]adapters.ExecResult{
			"cat /etc/os-release": {Stdout: "ID=debian\nVERSION_ID=\"13\"\nVERSION_CODENAME=trixie\n"},
		},
	}
}

// FakeConn is een nepverbinding. Responses: opdracht-bevat-sleutel -> uitkomst (sleutels in alfabetische
// volgorde geprobeerd); standaard exitcode 0 zonder uitvoer. Een sudo-opdracht met een andere eerste
// stdin-regel dan Password geeft exitcode 1 ("Sorry, try again.").
type FakeConn struct {
	Fingerprint     string
	Password        string
	AnyPassword     bool
	ConnectErr      error // elke Connect en HostKeyFingerprint faalt hiermee
	ConnectFailures int   // zoveel Connect-pogingen falen eerst ("connection refused")
	Responses       map[string]adapters.ExecResult
	Cmds            []string
	Stdins          []string
	Connects        int
	connected       bool
}

func (f *FakeConn) HostKeyFingerprint(ctx context.Context, addr string) (string, error) {
	if f.ConnectErr != nil {
		return "", f.ConnectErr
	}
	return f.Fingerprint, nil
}

func (f *FakeConn) Connect(ctx context.Context, addr, user, password, fingerprint string) error {
	f.Connects++
	if f.ConnectFailures > 0 {
		f.ConnectFailures--
		return errors.New("dial tcp: connection refused")
	}
	if f.ConnectErr != nil {
		return f.ConnectErr
	}
	if fingerprint != f.Fingerprint {
		return errors.New("hostsleutel komt niet overeen met de bevestigde vingerafdruk")
	}
	if !f.AnyPassword && password != f.Password {
		return errors.New("ssh: unable to authenticate, attempted methods [password]")
	}
	f.connected = true
	return nil
}

func (f *FakeConn) RunStdin(ctx context.Context, cmd, stdin string) (adapters.ExecResult, error) {
	f.Cmds = append(f.Cmds, cmd)
	f.Stdins = append(f.Stdins, stdin)
	if !f.connected {
		return adapters.ExecResult{}, errors.New("niet verbonden")
	}
	if strings.HasPrefix(cmd, "sudo -S") && !f.AnyPassword {
		first, _, _ := strings.Cut(stdin, "\n")
		if first != f.Password {
			return adapters.ExecResult{ExitCode: 1, Stderr: "Sorry, try again."}, nil
		}
	}
	keys := make([]string, 0, len(f.Responses))
	for k := range f.Responses {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if strings.Contains(cmd, k) {
			return f.Responses[k], nil
		}
	}
	return adapters.ExecResult{}, nil
}

func (f *FakeConn) Close() error {
	f.connected = false
	return nil
}
