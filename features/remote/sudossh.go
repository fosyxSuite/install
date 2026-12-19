package remote

import (
	"context"

	"fosyxinstaller/features/adapters"
)

// SudoSSH is een adapters.SSHClient die elke opdracht met sudo uitvoert (wachtwoord via stdin).
// Zo werken RemoteMachine.CreateToken en RealProxmox.ExecInLXC (pct exec) voor een sudoer.
type SudoSSH struct {
	Conn     Conn
	Password string
}

var _ adapters.SSHClient = (*SudoSSH)(nil)

// String en GoString tonen het wachtwoord nooit.
func (s SudoSSH) String() string   { return "SudoSSH{wachtwoord: ***}" }
func (s SudoSSH) GoString() string { return s.String() }

func (s *SudoSSH) Connect(ctx context.Context, t adapters.SSHTarget) error {
	return s.Conn.Connect(ctx, t.Addr, t.User, s.Password, t.Fingerprint)
}

func (s *SudoSSH) HostKeyFingerprint(ctx context.Context, addr string) (string, error) {
	return s.Conn.HostKeyFingerprint(ctx, addr)
}

func (s *SudoSSH) Run(ctx context.Context, cmd string) (adapters.ExecResult, error) {
	res, err := s.Conn.RunStdin(ctx, SudoCommand(cmd), SudoStdin(s.Password, ""))
	if err != nil {
		return res, &passwordFreeError{RedactPassword(err.Error(), s.Password)}
	}
	return res, nil
}

func (s *SudoSSH) Close() error { return s.Conn.Close() }

type passwordFreeError struct{ msg string }

func (e *passwordFreeError) Error() string { return e.msg }
