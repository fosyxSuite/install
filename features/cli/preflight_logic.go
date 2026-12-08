package cli

import (
	"errors"
	"fmt"
	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/hosts"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Omgevingsvariabelen waarmee de nepadapter een andere host simuleert (gelden alleen bij --adapter fake).
// EnvFakeMemory en EnvFakeClockDiff zijn de namen uit de story; de MB/SEC-namen blijven ook werken.
const (
	EnvFakeMemory       = "APP_FAKE_MEMORY"
	EnvFakeClockDiff    = "APP_FAKE_CLOCKDIFF"
	EnvFakeMemoryMB     = "APP_FAKE_MEMORY_MB"
	EnvFakeClockSkewSec = "APP_FAKE_CLOCK_SKEW_SEC"
)

// preflightItem is één controle in de uitvoer van `app preflight --json`.
type preflightItem struct {
	Naam        string `json:"naam"`
	Uitkomst    string `json:"uitkomst"`
	Toelichting string `json:"toelichting"`
}

// toPreflightItems zet controles om naar preflightItem (zelfde volgorde, nooit nil).
func toPreflightItems(checks []hosts.PreflightCheck, redact func(string) string) []preflightItem {
	items := make([]preflightItem, 0, len(checks))
	for _, c := range checks {
		items = append(items, preflightItem{Naam: c.Name, Uitkomst: c.Outcome, Toelichting: redact(c.Message)})
	}
	return items
}

// parsePreflightArgs haalt de hostnaam uit args: `--host NAAM` of `--host=NAAM`.
// Fouten (errors.New met leesbare tekst): geen --host, lege naam, onbekende vlag of extra argumenten.
// Een geheim als vlagwaarde bestaat hier niet; alleen --host is toegestaan.
func parsePreflightArgs(args []string) (string, error) {
	if len(args) == 0 {
		return "", errors.New("geen --host opgegeven")
	}
	var host string
	switch {
	case args[0] == "--host":
		if len(args) < 2 {
			return "", errors.New("--host heeft een waarde nodig")
		}
		host = args[1]
		args = args[2:]
	case strings.HasPrefix(args[0], "--host="):
		host = strings.TrimPrefix(args[0], "--host=")
		args = args[1:]
	case strings.HasPrefix(args[0], "-"):
		return "", fmt.Errorf("onbekende vlag: %s", args[0])
	default:
		return "", errors.New("geen --host opgegeven")
	}
	if len(args) > 0 {
		return "", fmt.Errorf("onverwacht extra argument: %s", args[0])
	}
	if host == "" {
		return "", errors.New("hostnaam is leeg")
	}
	return host, nil
}

// fakeEnvInt leest het eerste gevulde getal uit de variabelen in names (volgorde = voorrang).
// Geeft ok=false als geen enkele gezet is; een ongeldig getal geeft een fout met de variabelenaam.
func fakeEnvInt(getenv func(string) string, names ...string) (int, bool, error) {
	for _, n := range names {
		raw := getenv(n)
		if raw == "" {
			continue
		}
		v, err := strconv.Atoi(strings.TrimSpace(raw))
		if err != nil {
			return 0, false, fmt.Errorf("%s: geen geheel getal: %q", n, raw)
		}
		return v, true, nil
	}
	return 0, false, nil
}

// applyFakeSystem geeft een kopie van sc met de metingen van de nephost en overrides uit getenv:
// geheugen (MB) uit EnvFakeMemory of EnvFakeMemoryMB, klokverschil (seconden, mag negatief) uit
// EnvFakeClockDiff of EnvFakeClockSkewSec. Begin bij DefaultFakeSystemInfo() als sc.System nil is, anders
// bij een kopie van *sc.System. Zijn alle variabelen leeg: sc ongewijzigd. Wijzig de invoer nooit in place.
func applyFakeSystem(sc adapters.Scenario, getenv func(string) string) (adapters.Scenario, error) {
	mem, hasMem, err := fakeEnvInt(getenv, EnvFakeMemory, EnvFakeMemoryMB)
	if err != nil {
		return sc, err
	}
	skew, hasSkew, err := fakeEnvInt(getenv, EnvFakeClockDiff, EnvFakeClockSkewSec)
	if err != nil {
		return sc, err
	}
	if !hasMem && !hasSkew {
		return sc, nil
	}
	var sys adapters.SystemInfo
	if sc.System != nil {
		sys = *sc.System
	} else {
		sys = adapters.DefaultFakeSystemInfo()
	}
	if hasMem {
		sys.MemoryMB = mem
	}
	if hasSkew {
		sys.ClockSkewSeconds = skew
	}
	sc.System = &sys
	return sc, nil
}

// formatPreflightChecks maakt de tabel met kolommen msg["preflightColCheck"], msg["preflightColOutcome"],
// msg["preflightColNote"] en per controle Name, Outcome, Message. Uitlijning en opmaak precies als
// formatHostChecks in host_check_logic.go (breedte in runes, twee spaties, laatste kolom zonder opvulling,
// elke regel eindigt op "\n").
func formatPreflightChecks(checks []hosts.PreflightCheck, msg messages) string {
	rows := [][]string{{msg["preflightColCheck"], msg["preflightColOutcome"], msg["preflightColNote"]}}
	for _, c := range checks {
		rows = append(rows, []string{c.Name, c.Outcome, c.Message})
	}
	var widths [2]int
	for _, row := range rows {
		for i := 0; i < 2; i++ {
			if n := utf8.RuneCountInString(row[i]); n > widths[i] {
				widths[i] = n
			}
		}
	}
	var b strings.Builder
	for _, row := range rows {
		for i := 0; i < 2; i++ {
			b.WriteString(row[i])
			b.WriteString(strings.Repeat(" ", widths[i]-utf8.RuneCountInString(row[i])+2))
		}
		b.WriteString(row[2])
		b.WriteString("\n")
	}
	return b.String()
}
