package cli

import (
	"strconv"
	"strings"
)

// Lokale start op een Proxmox-host: pure besluitlogica (geen I/O).

// LocalConfirmPrompt is de enige vraag die de wizard op een Proxmox-host stelt.
const LocalConfirmPrompt = "FosyxCore wordt op deze machine geïnstalleerd. Akkoord? (yes/no)"

// LocalNotRootMessage is de melding als de installer niet als root draait.
const LocalNotRootMessage = "start als root: sudo ./fosyx-installer"

// DefaultPVEPort is de standaardpoort van de Proxmox-API.
const DefaultPVEPort = 8006

// LocalProbe bevat de waarnemingen van de huidige machine.
type LocalProbe struct {
	HasPveversion bool // `pveversion` staat in PATH
	HasEtcPve     bool // map /etc/pve bestaat
	HasPvesh      bool // `pvesh` staat in PATH
	UID           int  // effectieve gebruiker (0 = root)
}

// LocalDecision is het besluit van de lokale start.
type LocalDecision struct {
	Action   string // "install" of "stop"
	ExitCode int    // 0 of 1 (bij stop)
	Message  string // tekst voor stderr/stdout; leeg bij install
	Server   string // bij install: "localhost"
	Port     int    // bij install: poort van de Proxmox-API
	Changed  bool   // altijd false bij stop
}

// IsProxmoxShell geeft true als pveversion, /etc/pve en pvesh alle drie aanwezig zijn.
// Doc: alleen true als HasPveversion && HasEtcPve && HasPvesh; root is hier niet van belang.
func IsProxmoxShell(p LocalProbe) bool {
	return p.HasPveversion && p.HasEtcPve && p.HasPvesh
}

// CheckLocalRoot geeft "" als p.UID == 0, anders LocalNotRootMessage.
func CheckLocalRoot(p LocalProbe) string {
	if p.UID == 0 {
		return ""
	}
	return LocalNotRootMessage
}

// ParseYesNo zet een antwoord om: "yes"/"y"/"ja"/"j" (hoofdletters en spaties negeren) is
// (true, true); "no"/"n"/"nee" is (false, true); al het andere (ook leeg) is (false, false).
func ParseYesNo(answer string) (yes bool, ok bool) {
	switch strings.ToLower(strings.TrimSpace(answer)) {
	case "yes", "y", "ja", "j":
		return true, true
	case "no", "n", "nee":
		return false, true
	default:
		return false, false
	}
}

// DetectPVEPort bepaalt de poort van de Proxmox-API.
// listening = uitvoer van `ss -tlnp` (regels met "pveproxy"; lokaal adres als "*:8007" of "0.0.0.0:8007" of "[::]:8007");
// config = inhoud van /etc/default/pveproxy (kan een regel `LISTEN_PORT=8007`/`PORT=8007` bevatten).
// Volgorde: 1) luisterende pveproxy-poort, 2) poort uit config, 3) DefaultPVEPort.
// Ongeldige of niet-numerieke waarden (0, >65535) worden genegeerd. IPv4-only: IPv6-adressen alleen als de poort telt zonder ander resultaat.
func DetectPVEPort(listening, config string) int {
	const def = 8006
	var v6 int
	for _, line := range strings.Split(listening, "\n") {
		if !strings.Contains(line, "pveproxy") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}
		local := fields[3]
		i := strings.LastIndex(local, ":")
		if i < 0 {
			continue
		}
		p, ok := parsePVEPortNum(local[i+1:])
		if !ok {
			continue
		}
		if strings.HasPrefix(local, "[") {
			if v6 == 0 {
				v6 = p
			}
			continue
		}
		return p
	}
	for _, line := range strings.Split(config, "\n") {
		k, v, found := strings.Cut(strings.TrimSpace(line), "=")
		if !found {
			continue
		}
		k = strings.TrimSpace(k)
		if k != "LISTEN_PORT" && k != "PORT" {
			continue
		}
		if p, ok := parsePVEPortNum(strings.Trim(strings.TrimSpace(v), `"'`)); ok {
			return p
		}
	}
	if v6 != 0 {
		return v6
	}
	return def
}

// parsePVEPortNum zet s om naar een poortnummer; alleen cijfers, 1..65535.
func parsePVEPortNum(s string) (int, bool) {
	n, err := strconv.ParseUint(s, 10, 16)
	if err != nil || n == 0 {
		return 0, false
	}
	return int(n), true
}

// DecideLocalStart combineert alles voor een start zonder parameters op een Proxmox-host.
// Stappen: niet-Proxmox → Action "none" (ExitCode 0, andere flow neemt het over);
// geen root → Action "stop", ExitCode 1, Message LocalNotRootMessage;
// antwoord no → Action "stop", ExitCode 0, Changed false;
// onbekend antwoord → Action "stop", ExitCode 2 met korte uitleg "antwoord yes of no";
// yes → Action "install", Server "localhost", Port DetectPVEPort(listening, config).
func DecideLocalStart(p LocalProbe, answer, listening, config string) LocalDecision {
	if !IsProxmoxShell(p) {
		return LocalDecision{Action: "none", ExitCode: 0}
	}
	if msg := CheckLocalRoot(p); msg != "" {
		return LocalDecision{Action: "stop", ExitCode: 1, Message: msg}
	}
	yes, ok := ParseYesNo(answer)
	if !ok {
		return LocalDecision{Action: "stop", ExitCode: 2, Message: "antwoord yes of no"}
	}
	if !yes {
		return LocalDecision{Action: "stop", ExitCode: 0, Changed: false}
	}
	return LocalDecision{
		Action:   "install",
		ExitCode: 0,
		Server:   "localhost",
		Port:     DetectPVEPort(listening, config),
	}
}
