package remote

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"
	"unicode"

	"fosyxinstaller/features/adapters"
)

// ShellQuote zet s tussen enkele aanhalingstekens voor sh.
func ShellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// SudoCommand verpakt cmd als sudo-opdracht die het wachtwoord van stdin leest (geen prompt).
func SudoCommand(cmd string) string {
	return "sudo -S -p '' sh -c " + ShellQuote(cmd)
}

// SudoStdin zet het wachtwoord als eerste regel voor de eigenlijke stdin van het commando.
func SudoStdin(password, stdin string) string {
	return password + "\n" + stdin
}

// RedactPassword vervangt het wachtwoord in text door "***" (leeg wachtwoord: ongewijzigd).
func RedactPassword(text, password string) string {
	if password == "" {
		return text
	}
	return strings.ReplaceAll(text, password, "***")
}

// lastLine geeft de laatste niet-lege regel van s.
func lastLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}

// ParseConnString leest "user@host" of "user@host:poort" (spaties rondom worden genegeerd).
// Poort ontbreekt: DefaultPort. Alle fouten zijn ErrConnFormat: lege invoer, geen of meer dan één "@",
// lege user of host, spaties in user/host, meer dan één ":" (geen IPv6), poort leeg, geen getal
// of buiten 1-65535.
// Voorbeelden: "admin@servername" -> {admin servername 22}; "admin@10.0.0.5:2222" -> poort 2222.
func ParseConnString(s string) (Target, error) {
	s = strings.TrimSpace(s)
	if s == "" || strings.Count(s, "@") != 1 {
		return Target{}, ErrConnFormat
	}
	at := strings.IndexByte(s, '@')
	user, rest := s[:at], s[at+1:]
	if user == "" || strings.IndexFunc(user, unicode.IsSpace) >= 0 {
		return Target{}, ErrConnFormat
	}

	host := rest
	port := DefaultPort
	switch strings.Count(rest, ":") {
	case 0:
		// geen poort: DefaultPort
	case 1:
		i := strings.IndexByte(rest, ':')
		host = rest[:i]
		// ParseUint accepteert geen teken (+/-) en geen lege invoer.
		n, err := strconv.ParseUint(rest[i+1:], 10, 16)
		if err != nil || n < 1 {
			return Target{}, ErrConnFormat
		}
		port = int(n)
	default:
		return Target{}, ErrConnFormat
	}

	if host == "" || strings.IndexFunc(host, unicode.IsSpace) >= 0 {
		return Target{}, ErrConnFormat
	}
	return Target{User: user, Host: host, Port: port}, nil
}

// ClassifySudoCheck beoordeelt de uitkomst van SudoCheckCmd op de doelhost t.
// runErr != nil (verbinding/uitvoering mislukt): geef runErr terug (niet als sudo-melding).
// ExitCode 0: nil. Anders exact de fout
// "gebruiker <t.User> mag geen sudo uitvoeren op <t.Host>; voeg hem toe aan de groep sudo".
func ClassifySudoCheck(res adapters.ExecResult, runErr error, t Target) error {
	if runErr != nil {
		return runErr
	}
	if res.ExitCode == 0 {
		return nil
	}
	return errors.New("gebruiker " + t.User + " mag geen sudo uitvoeren op " + t.Host + "; voeg hem toe aan de groep sudo")
}

// CheckTargetDebian13 leest de tekst van /etc/os-release van de doelhost (ID, VERSION_ID,
// VERSION_CODENAME; waarden mogen tussen aanhalingstekens staan). Geldig is ID=debian met
// VERSION_ID 13 of 13.x, of codename trixie. Anders de fout
// "de doelhost moet Debian 13 (trixie) zijn; gevonden: <id> <versie>" (bv. "debian 12", "ubuntu 24.04";
// onbekend: "onbekend"). Neem de parser over uit features/cli/pvelocal_cmd.go: isDebian13OSRelease.
func CheckTargetDebian13(osRelease string) error {
	var id, versionID, codename string
	for _, raw := range strings.Split(osRelease, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		v = strings.TrimSpace(v)
		if len(v) >= 2 && ((v[0] == '"' && v[len(v)-1] == '"') || (v[0] == '\'' && v[len(v)-1] == '\'')) {
			v = v[1 : len(v)-1]
		}
		switch strings.TrimSpace(k) {
		case "ID":
			id = strings.ToLower(v)
		case "VERSION_ID":
			versionID = v
		case "VERSION_CODENAME":
			codename = strings.ToLower(v)
		}
	}
	if id == "debian" && (versionID == "13" || strings.HasPrefix(versionID, "13.") || codename == "trixie") {
		return nil
	}
	versie := versionID
	if versie == "" {
		versie = codename
	}
	gevonden := strings.TrimSpace(id + " " + versie)
	if gevonden == "" {
		gevonden = "onbekend"
	}
	return fmt.Errorf("de doelhost moet Debian 13 (trixie) zijn; gevonden: %s", gevonden)
}

// ExplainConnectError maakt van een verbindings- of loginfout één regel in gewone taal:
// "verbinding met <host>:<poort> mislukt: <oorzaak>". Oorzaak: "time-out" (bij "timeout", "i/o timeout"
// of context.DeadlineExceeded), "geweigerd" (bij "refused"), "verkeerd wachtwoord" (bij
// "unable to authenticate" of "permission denied"), "host niet gevonden" (bij "no such host"),
// anders de tekst van de fout. Geen inhoud van de fout wordt weggelaten behalve dat nooit een wachtwoord erin staat.
func ExplainConnectError(err error, t Target) string {
	msg := ""
	if err != nil {
		msg = err.Error()
	}
	lower := strings.ToLower(msg)

	var oorzaak string
	switch {
	case errors.Is(err, context.DeadlineExceeded), strings.Contains(lower, "timeout"):
		oorzaak = "time-out"
	case strings.Contains(lower, "refused"):
		oorzaak = "geweigerd"
	case strings.Contains(lower, "unable to authenticate"), strings.Contains(lower, "permission denied"):
		oorzaak = "verkeerd wachtwoord"
	case strings.Contains(lower, "no such host"):
		oorzaak = "host niet gevonden"
	default:
		oorzaak = msg
	}

	return "verbinding met " + t.Addr() + " mislukt: " + oorzaak
}

// WaitForSSH roept try herhaaldelijk aan tot hij nil geeft. Eerste poging direct. Na een fout:
// is clk.Now() >= start+timeout, geef dan de fout "na <timeout> nog steeds geen SSH-verbinding: <laatste fout>"
// (timeout via time.Duration.String, bv. "10m0s"); anders clk.Sleep(interval) en opnieuw. Stopt met
// ctx.Err() als ctx klaar is. Geen willekeur, geen time.Now() (alleen clk).
func WaitForSSH(ctx context.Context, try func(context.Context) error, clk Clock, timeout, interval time.Duration) error {
	start := clk.Now()
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		err := try(ctx)
		if err == nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if !clk.Now().Before(start.Add(timeout)) {
			return fmt.Errorf("na %s nog steeds geen SSH-verbinding: %w", timeout, err)
		}
		clk.Sleep(interval)
	}
}

// CheckPveVersion controleert de uitvoer van `pveversion`: moet beginnen met "pve-manager/9"
// (na trimmen) en dan een "." of "/" hebben. Anders een fout met de gevonden uitvoer ("leeg" bij niets),
// bv. "Proxmox VE 9 verwacht; gevonden: pve-manager/8.4.1/...".
func CheckPveVersion(out string) error {
	s := strings.TrimSpace(out)
	if s == "" {
		return fmt.Errorf("Proxmox VE 9 verwacht; gevonden: leeg")
	}
	const prefix = "pve-manager/9"
	if strings.HasPrefix(s, prefix) && len(s) > len(prefix) && (s[len(prefix)] == '.' || s[len(prefix)] == '/') {
		return nil
	}
	return fmt.Errorf("Proxmox VE 9 verwacht; gevonden: %s", s)
}

// CheckVmbr0IPv4 controleert de uitvoer van `ip -4 -o addr show dev vmbr0`: er moet een regel met
// "inet " en een IPv4-adres in staan. Anders de fout "vmbr0 heeft geen IPv4-adres".
func CheckVmbr0IPv4(out string) error {
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		for i := 0; i+1 < len(f); i++ {
			if f[i] != "inet" {
				continue
			}
			addr := f[i+1]
			if j := strings.IndexByte(addr, '/'); j >= 0 {
				addr = addr[:j]
			}
			if strings.Contains(addr, ":") {
				continue
			}
			if ip := net.ParseIP(addr); ip != nil && ip.To4() != nil {
				return nil
			}
		}
	}
	return errors.New("vmbr0 heeft geen IPv4-adres")
}
