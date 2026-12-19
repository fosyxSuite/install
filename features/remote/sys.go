package remote

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/pvelocal"
)

// RemoteSys voert pvelocal.Sys uit op de doelhost, alles met sudo. Het wachtwoord staat alleen hier
// (geheugen) en gaat uitsluitend via stdin mee; het komt nooit in een commando of foutmelding.
type RemoteSys struct {
	Conn     Conn
	Password string
}

// String en GoString tonen het wachtwoord nooit.
func (s RemoteSys) String() string   { return "RemoteSys{wachtwoord: ***}" }
func (s RemoteSys) GoString() string { return s.String() }

// sudo voert cmd uit met sudo en stdin; een verbindingsfout wordt een fout zonder wachtwoord.
func (s *RemoteSys) sudo(ctx context.Context, cmd, stdin string) (adapters.ExecResult, error) {
	res, err := s.Conn.RunStdin(ctx, SudoCommand(cmd), SudoStdin(s.Password, stdin))
	if err != nil {
		return res, errors.New(RedactPassword(err.Error(), s.Password))
	}
	return res, nil
}

// exitError geeft nil bij exitcode 0; anders een fout met de laatste regel van stderr (zonder wachtwoord),
// of "exitcode N" als stderr leeg is.
func (s *RemoteSys) exitError(res adapters.ExecResult) error {
	if res.ExitCode == 0 {
		return nil
	}
	line := ""
	if res.Stderr != "" {
		line = RedactPassword(lastLine(res.Stderr), s.Password)
	}
	if line == "" {
		line = fmt.Sprintf("exitcode %d", res.ExitCode)
	}
	return errors.New(line)
}

var _ pvelocal.Sys = (*RemoteSys)(nil)

// ReadFile leest path op de doelhost: sudo-opdracht `test -e <p> || exit 44; cat <p>` (p met ShellQuote).
// Exitcode 44: fout waarvoor errors.Is(err, os.ErrNotExist) waar is. Andere fout: via exitError.
func (s *RemoteSys) ReadFile(path string) ([]byte, error) {
	p := ShellQuote(path)
	res, err := s.sudo(context.Background(), "test -e "+p+" || exit 44; cat "+p, "")
	if err != nil {
		return nil, err
	}
	if res.ExitCode == 44 {
		return nil, fmt.Errorf("%s: %w", path, os.ErrNotExist)
	}
	if err := s.exitError(res); err != nil {
		return nil, err
	}
	return []byte(res.Stdout), nil
}

// WriteFile schrijft data naar path: sudo-opdracht `mkdir -p <dir> && cat > <p> && chmod <mode octaal> <p>`
// (alles met ShellQuote), data als stdin (na de wachtwoordregel). Fout via exitError.
func (s *RemoteSys) WriteFile(path string, data []byte, mode uint32) error {
	dir := "."
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '/' {
			dir = path[:i]
			if dir == "" {
				dir = "/"
			}
			break
		}
	}
	p := ShellQuote(path)
	cmd := "mkdir -p " + ShellQuote(dir) + " && cat > " + p + " && chmod " + strconv.FormatUint(uint64(mode), 8) + " " + p
	res, err := s.sudo(context.Background(), cmd, string(data))
	if err != nil {
		return err
	}
	return s.exitError(res)
}

// Remove verwijdert path (`rm -f <p>`); een ontbrekend bestand is geen fout.
func (s *RemoteSys) Remove(path string) error {
	res, err := s.sudo(context.Background(), "rm -f "+ShellQuote(path), "")
	if err != nil {
		return err
	}
	return s.exitError(res)
}

// Run voert c uit: opdracht `env K=V ... <Name> <Args...>` (alles ShellQuote; env gesorteerd op sleutel,
// alleen als c.Env niet leeg is), c.Stdin als stdin na de wachtwoordregel. Geeft stdout terug. Bij een fout:
// de fout van exitError (laatste foutregel, zoals pvelocal.RealSys.Run dat doet).
func (s *RemoteSys) Run(ctx context.Context, c pvelocal.Cmd) (string, error) {
	parts := make([]string, 0, len(c.Args)+3)
	if len(c.Env) > 0 {
		keys := make([]string, 0, len(c.Env))
		for k := range c.Env {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts = append(parts, "env")
		for _, k := range keys {
			parts = append(parts, ShellQuote(k+"="+c.Env[k]))
		}
	}
	parts = append(parts, ShellQuote(c.Name))
	for _, a := range c.Args {
		parts = append(parts, ShellQuote(a))
	}
	res, err := s.sudo(ctx, strings.Join(parts, " "), c.Stdin)
	if err != nil {
		return "", err
	}
	if e := s.exitError(res); e != nil {
		return res.Stdout, e
	}
	return res.Stdout, nil
}

// Download haalt url op de doelhost op met `curl -fsSL --max-time 60 <url> || wget -q -T 60 -O - <url>`
// (url met ShellQuote) en geeft stdout als bytes. Fout: "download mislukt: <exitError>"; meer dan 1 MiB: fout.
func (s *RemoteSys) Download(ctx context.Context, url string) ([]byte, error) {
	const maxSize = 1 << 20
	u := ShellQuote(url)
	cmd := "curl -fsSL --max-time 60 " + u + " || wget -q -T 60 -O - " + u
	res, err := s.Conn.RunStdin(ctx, cmd, "")
	if err != nil {
		return nil, fmt.Errorf("download mislukt: %s", RedactPassword(err.Error(), s.Password))
	}
	if err := s.exitError(res); err != nil {
		return nil, fmt.Errorf("download mislukt: %w", err)
	}
	if len(res.Stdout) > maxSize {
		return nil, errors.New("download mislukt: groter dan 1 MiB")
	}
	return []byte(res.Stdout), nil
}

// Reboot herstart de doelhost zonder te wachten op het einde van de verbinding: sudo-opdracht
// `(sleep 3; systemctl reboot) </dev/null >/dev/null 2>&1 &`. Fout via exitError.
func (s *RemoteSys) Reboot(ctx context.Context) error {
	res, err := s.sudo(ctx, "(sleep 3; systemctl reboot) </dev/null >/dev/null 2>&1 &", "")
	if err != nil {
		return err
	}
	return s.exitError(res)
}
