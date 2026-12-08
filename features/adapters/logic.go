package adapters

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// ParseAdapterKind zet de gekozen waarde om naar AdapterFake of AdapterReal.
// Spaties eromheen en hoofdletters worden genegeerd; leeg = AdapterReal.
// Anders: fout die ErrUnknownAdapter omwikkelt (fmt.Errorf("%w: %q", ...))
// en de ingevoerde waarde noemt.
func ParseAdapterKind(s string) (string, error) {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return AdapterReal, nil
	}
	switch strings.ToLower(trimmed) {
	case "fake":
		return AdapterFake, nil
	case "real":
		return AdapterReal, nil
	default:
		return "", fmt.Errorf("%w: %q", ErrUnknownAdapter, s)
	}
}

// ParseScenario leest een scenario uit JSON. Onbekende velden, ongeldige JSON
// of een sleutel in "fail" die niet in AllSteps staat geeft een fout die
// ErrScenarioInvalid omwikkelt (met uitleg welk deel fout is). Een leeg
// object {} is geldig (alles standaard).
func ParseScenario(data []byte) (Scenario, error) {
	var sc Scenario
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&sc); err != nil {
		return Scenario{}, fmt.Errorf("%w: %v", ErrScenarioInvalid, err)
	}
	for key := range sc.Fail {
		known := false
		for _, st := range AllSteps {
			if st == key {
				known = true
				break
			}
		}
		if !known {
			return Scenario{}, fmt.Errorf("%w: onbekende stap %q in \"fail\"", ErrScenarioInvalid, key)
		}
	}
	return sc, nil
}

// FailureFor geeft nil als het scenario voor deze stap geen fout bevat. Anders
// een fout die ErrStepFailed omwikkelt en de stapnaam en de melding uit
// s.Fail[step] bevat (bv. "step failed: stap version: verbinding geweigerd").
func (s Scenario) FailureFor(step string) error {
	msg, ok := s.Fail[step]
	if !ok {
		return nil
	}
	return fmt.Errorf("%w: stap %s: %s", ErrStepFailed, step, msg)
}

var versionRe = regexp.MustCompile(`(\d+)(?:\.(\d+))?`)

// ParseVersion haalt major en minor uit een Proxmox-versietekst. Geldig zijn
// o.a. "8.2.4", "7.4-1", "pve-manager/8.1.3/abc" en "8" (minor 0): het
// eerste voorkomen van <getal>[.<getal>] telt. Geen getal: fout.
func ParseVersion(v string) (major, minor int, err error) {
	m := versionRe.FindStringSubmatch(v)
	if m == nil {
		return 0, 0, fmt.Errorf("onleesbare Proxmox-versie %q", v)
	}
	major, err = strconv.Atoi(m[1])
	if err != nil {
		return 0, 0, fmt.Errorf("onleesbare Proxmox-versie %q", v)
	}
	if m[2] != "" {
		minor, _ = strconv.Atoi(m[2])
	}
	return major, minor, nil
}

// CheckVersion geeft nil als de versie >= MinProxmoxMajor.0 is. Een te oude
// versie geeft fmt.Errorf("%w: %s", ErrVersionTooOld, v). Een onleesbare
// versie geeft de fout van ParseVersion (dus niet ErrVersionTooOld).
func CheckVersion(v string) error {
	major, _, err := ParseVersion(v)
	if err != nil {
		return err
	}
	if major < MinProxmoxMajor {
		return fmt.Errorf("%w: %s", ErrVersionTooOld, v)
	}
	return nil
}

// MissingPrivileges geeft de rechten uit RequiredPrivileges (in die volgorde)
// die niet in have staan. Alles aanwezig: lege (niet-nil) slice.
func MissingPrivileges(have []string) []string {
	set := map[string]bool{}
	for _, h := range have {
		set[h] = true
	}
	missing := []string{}
	for _, r := range RequiredPrivileges {
		if !set[r] {
			missing = append(missing, r)
		}
	}
	return missing
}

// BuildHostCheck bouwt het rapport. VersionOK = CheckVersion(version)==nil.
// MissingPrivileges via MissingPrivileges(have). Problems (Nederlandse zinnen,
// in deze volgorde, alleen als van toepassing):
//   - versie te oud/onleesbaar: "Proxmox-versie <v> is te oud; minimaal <MinProxmoxMajor>.0 nodig."
//   - ontbrekende rechten: "Ontbrekende rechten: A, B. Geef het API-token deze rechten op pad /."
//   - geen opslag die Active is en "rootdir" in Content heeft:
//     "Geen actieve opslag voor containers (rootdir). Voeg opslag toe in Proxmox."
//   - geen bridges: "Geen netwerkbridge gevonden. Maak een bridge (bv. vmbr0) in Proxmox."
//
// OK = len(Problems)==0. Nil-slices worden lege slices (voor JSON).
func BuildHostCheck(host, adapter, version string, have []string, storages []Storage, bridges []Bridge) HostCheck {
	hc := HostCheck{Host: host, Adapter: adapter, Version: version,
		VersionOK:         CheckVersion(version) == nil,
		MissingPrivileges: MissingPrivileges(have),
		Storages:          storages, Bridges: bridges, Problems: []string{}}
	if hc.Storages == nil {
		hc.Storages = []Storage{}
	}
	if hc.Bridges == nil {
		hc.Bridges = []Bridge{}
	}
	if !hc.VersionOK {
		hc.Problems = append(hc.Problems, fmt.Sprintf("Proxmox-versie %s is te oud; minimaal %d.0 nodig.", version, MinProxmoxMajor))
	}
	if len(hc.MissingPrivileges) > 0 {
		hc.Problems = append(hc.Problems, fmt.Sprintf("Ontbrekende rechten: %s. Geef het API-token deze rechten op pad /.",
			strings.Join(hc.MissingPrivileges, ", ")))
	}
	if !hasRootdirStorage(hc.Storages) {
		hc.Problems = append(hc.Problems, "Geen actieve opslag voor containers (rootdir). Voeg opslag toe in Proxmox.")
	}
	if len(hc.Bridges) == 0 {
		hc.Problems = append(hc.Problems, "Geen netwerkbridge gevonden. Maak een bridge (bv. vmbr0) in Proxmox.")
	}
	hc.OK = len(hc.Problems) == 0
	return hc
}

func hasRootdirStorage(storages []Storage) bool {
	for _, s := range storages {
		if !s.Active {
			continue
		}
		for _, c := range s.Content {
			if c == "rootdir" {
				return true
			}
		}
	}
	return false
}

// FormatHostCheck maakt de leesbare tekst (eindigt met newline). Regels met
// uitgelijnde labels: Host, Adapter, Versie ("8.2.4 (ok)" of "6.4-1 (te oud)"),
// Rechten ("ok" of "ontbreekt: A, B"), dan een kop "Opslag" met per opslag een
// regel (naam, type, vrij in GB, actief ja/nee), een kop "Netwerk" met per
// bridge naam en adres, bij problemen een kop "Problemen" met per probleem een
// regel "- <tekst>", en als laatste regel "Uitkomst: gereed" of "Uitkomst: niet gereed".
func FormatHostCheck(hc HostCheck) string {
	var b strings.Builder
	ver := hc.Version + " (ok)"
	if !hc.VersionOK {
		ver = hc.Version + " (te oud)"
	}
	priv := "ok"
	if len(hc.MissingPrivileges) > 0 {
		priv = "ontbreekt: " + strings.Join(hc.MissingPrivileges, ", ")
	}
	fmt.Fprintf(&b, "%-9s %s\n", "Host:", hc.Host)
	fmt.Fprintf(&b, "%-9s %s\n", "Adapter:", hc.Adapter)
	fmt.Fprintf(&b, "%-9s %s\n", "Versie:", ver)
	fmt.Fprintf(&b, "%-9s %s\n", "Rechten:", priv)
	b.WriteString("\nOpslag\n")
	for _, s := range hc.Storages {
		active := "nee"
		if s.Active {
			active = "ja"
		}
		fmt.Fprintf(&b, "  %s (%s) vrij: %d GB, actief: %s\n", s.Name, s.Type, s.FreeBytes>>30, active)
	}
	b.WriteString("\nNetwerk\n")
	for _, br := range hc.Bridges {
		fmt.Fprintf(&b, "  %s %s\n", br.Name, br.Address)
	}
	if len(hc.Problems) > 0 {
		b.WriteString("\nProblemen\n")
		for _, p := range hc.Problems {
			fmt.Fprintf(&b, "- %s\n", p)
		}
	}
	if hc.OK {
		b.WriteString("\nUitkomst: gereed\n")
	} else {
		b.WriteString("\nUitkomst: niet gereed\n")
	}
	return b.String()
}

// FriendlyError maakt van een fout een melding in gewone Nederlandse taal met
// wat de gebruiker kan doen (één of meer regels, zonder afsluitende newline).
//   - ErrUnknownAdapter: noemt de fout en "Geldige waarden voor --adapter (of APP_ADAPTER) zijn: fake, real."
//   - ErrVersionTooOld: bevat "te oud", de versie uit de fout, "minimaal Proxmox VE 8.0" en "Werk Proxmox bij".
//   - ErrHostNotReady: "De host is niet gereed voor Fosyx Core. Los de problemen hierboven op en voer de controle opnieuw uit."
//   - ErrStepFailed: de foutmelding plus "Controleer adres, token en netwerkverbinding en probeer het opnieuw."
//   - ErrScenarioInvalid: de fout plus "Gebruik een JSON-bestand of een van: <ScenarioNames()>." (de volledige lijst, ook de terugdraai-scenario's)
//   - ErrUsage: de foutmelding plus "Zie 'app help'."
//   - overige fouten: "Er ging iets mis: <fout>."
//
// Bevat nooit geheimen; nil geeft "".
func FriendlyError(err error) string {
	if err == nil {
		return ""
	}
	switch {
	case errors.Is(err, ErrUnknownAdapter):
		return err.Error() + "\nGeldige waarden voor --adapter (of APP_ADAPTER) zijn: fake, real."
	case errors.Is(err, ErrVersionTooOld):
		return fmt.Sprintf("De Proxmox-versie is te oud (%s). Fosyx Core vraagt minimaal Proxmox VE %d.0. Werk Proxmox bij en probeer het opnieuw.",
			err.Error(), MinProxmoxMajor)
	case errors.Is(err, ErrHostNotReady):
		return "De host is niet gereed voor Fosyx Core. Los de problemen hierboven op en voer de controle opnieuw uit."
	case errors.Is(err, ErrStepFailed):
		return err.Error() + "\nControleer adres, token en netwerkverbinding en probeer het opnieuw."
	case errors.Is(err, ErrScenarioInvalid):
		return err.Error() + "\nGebruik een JSON-bestand of een van: " + strings.Join(ScenarioNames(), ", ") + "."
	case errors.Is(err, ErrUsage):
		return err.Error() + "\nZie 'app help'."
	}
	return fmt.Sprintf("Er ging iets mis: %v.", err)
}

// ExitCode: nil -> 0; ErrUnknownAdapter, ErrScenarioInvalid of ErrUsage -> 2;
// alle andere fouten -> 1.
func ExitCode(err error) int {
	if err == nil {
		return 0
	}
	if errors.Is(err, ErrUnknownAdapter) || errors.Is(err, ErrScenarioInvalid) || errors.Is(err, ErrUsage) {
		return 2
	}
	return 1
}

// SplitGlobalArgs haalt de globale vlaggen overal uit args: --adapter X,
// --adapter=X, --scenario X, --scenario=X en --json. De overige argumenten
// blijven in volgorde in rest. Ontbreekt de waarde van --adapter/--scenario
// dan volgt een fout die ErrUsage omwikkelt. Andere vlaggen blijven in rest
// (de subcommando's verwerken die). Het argument "--" wordt niet bijzonder behandeld.
func SplitGlobalArgs(args []string) (GlobalOptions, []string, error) {
	var opts GlobalOptions
	rest := []string{}
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--json":
			opts.JSON = true
		case a == "--adapter" || a == "--scenario":
			if i+1 >= len(args) {
				return GlobalOptions{}, nil, fmt.Errorf("%w: %s heeft een waarde nodig", ErrUsage, a)
			}
			i++
			if a == "--adapter" {
				opts.Adapter = args[i]
			} else {
				opts.Scenario = args[i]
			}
		case strings.HasPrefix(a, "--adapter="):
			opts.Adapter = strings.TrimPrefix(a, "--adapter=")
		case strings.HasPrefix(a, "--scenario="):
			opts.Scenario = strings.TrimPrefix(a, "--scenario=")
		default:
			rest = append(rest, a)
		}
	}
	return opts, rest, nil
}

// AuthHeader geeft de waarde van de Authorization-header voor een Proxmox
// API-token: "PVEAPIToken=<tokenID>=<secret>".
func AuthHeader(tokenID, secret string) string {
	return "PVEAPIToken=" + tokenID + "=" + secret
}
