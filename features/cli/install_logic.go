package cli

import (
	"fmt"
	"strconv"
	"strings"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/installer"
)

// Vaste waarden van de container voor Fosyx Core (er zijn nog geen vlaggen voor).
const (
	installVMID         = 100
	installTemplate     = "local:vztmpl/debian-12-standard_12.7-1_amd64.tar.zst"
	installCores        = 2
	installMemoryMB     = 4096
	installDiskGB       = 20
	installMasterKeyEnv = "APP_MASTER_KEY"
)

// buildLXCSpec maakt de containerbeschrijving uit de configuratie: Hostname = Name,
// Storage en Bridge uit de configuratie, IPConfig "dhcp" bij DHCP en anders het
// (getrimde) statische IP, de overige velden uit de constanten hierboven.
func buildLXCSpec(cfg installConfig) adapters.LXCSpec {
	ip := "dhcp"
	if !cfg.DHCP {
		ip = strings.TrimSpace(cfg.IP)
	}
	return adapters.LXCSpec{
		VMID: installVMID, Hostname: cfg.Name, Template: installTemplate,
		Storage: cfg.Storage, Bridge: cfg.Bridge, IPConfig: ip,
		Cores: installCores, MemoryMB: installMemoryMB, DiskGB: installDiskGB,
	}
}

// formatInstallFailure maakt de foutmelding voor stderr uit een mislukt RunResult
// (res.Steps en res.FailedStep; res.Err wordt niet gebruikt). Regels, gescheiden
// door "\n", zonder afsluitende nieuwe regel:
//
//  1. WAT mislukte: fmt.Sprintf(msg["installWhat"], failed, label) met failed =
//     res.FailedStep en label = msg["step."+failed] (bestaat die sleutel niet:
//     label = failed).
//  2. WAAROM: fmt.Sprintf(msg["installWhy"], cause). cause = Error van de stap
//     met naam failed in res.Steps, zonder het voorvoegsel
//     adapters.ErrStepFailed.Error()+": stap "+failed+": " (alleen als het erin
//     staat) en getrimd. Is cause leeg (of er is geen stap): msg["installUnknownCause"].
//  3. WAT NU: fmt.Sprintf(msg["installNext"], next). next = msg["next."+failed],
//     of msg["next.default"] als die sleutel ontbreekt; daarin wordt de tekst
//     "{vmid}" vervangen door strconv.Itoa(vmid) en "{name}" door name.
//  4. Alleen als GEEN stap in res.Steps Status installer.StatusRollbackFailed
//     heeft: msg["installClean"] als vierde regel. Anders ontbreekt deze regel
//     (de aparte waarschuwing van formatRollbackWarning volgt dan).
//
// Het woord "terugdraaien" mag in de uitvoer van deze functie niet voorkomen
// (dat is voorbehouden aan de waarschuwing).
func formatInstallFailure(res installer.RunResult, vmid int, name string, msg messages) string {
	failed := res.FailedStep

	label, ok := msg["step."+failed]
	if !ok {
		label = failed
	}

	cause := ""
	for _, s := range res.Steps {
		if s.Name == failed {
			cause = s.Error
			break
		}
	}
	cause = strings.TrimPrefix(cause, adapters.ErrStepFailed.Error()+": stap "+failed+": ")
	cause = strings.TrimSpace(cause)
	if cause == "" {
		cause = msg["installUnknownCause"]
	}

	next, ok := msg["next."+failed]
	if !ok {
		next = msg["next.default"]
	}
	next = strings.ReplaceAll(next, "{vmid}", strconv.Itoa(vmid))
	next = strings.ReplaceAll(next, "{name}", name)

	lines := []string{
		fmt.Sprintf(msg["installWhat"], failed, label),
		fmt.Sprintf(msg["installWhy"], cause),
		fmt.Sprintf(msg["installNext"], next),
	}

	rollbackFailed := false
	for _, s := range res.Steps {
		if s.Status == installer.StatusRollbackFailed {
			rollbackFailed = true
			break
		}
	}
	if !rollbackFailed {
		lines = append(lines, msg["installClean"])
	}

	return strings.Join(lines, "\n")
}

// formatRollbackWarning maakt de aparte waarschuwing voor het geval het terugdraaien
// (of opruimen) zelf faalde. Geen enkele stap in res.Steps met Status
// installer.StatusRollbackFailed -> "" (lege string). Anders, gescheiden door "\n",
// zonder afsluitende nieuwe regel:
//   - eerste regel: msg["warnHeading"];
//   - per stap met Status rollback_failed, in volgorde van res.Steps, twee regels:
//     "  - " + instructie  en  "    " + fmt.Sprintf(msg["warnReason"], plainCause(step.RollbackError)).
//     instructie = msg["warn."+step.Name] (ontbreekt die sleutel: msg["warn.default"])
//     met "{vmid}" -> strconv.Itoa(vmid), "{name}" -> name en "{step}" -> step.Name.
//
// De waarschuwing noemt dus welke container (id en naam) handmatig opgeruimd moet worden.
func formatRollbackWarning(res installer.RunResult, vmid int, name string, msg messages) string {
	var lines []string
	for _, step := range res.Steps {
		if step.Status != installer.StatusRollbackFailed {
			continue
		}
		if len(lines) == 0 {
			lines = append(lines, msg["warnHeading"])
		}
		instruction, ok := msg["warn."+step.Name]
		if !ok {
			instruction = msg["warn.default"]
		}
		instruction = strings.NewReplacer(
			"{vmid}", strconv.Itoa(vmid),
			"{name}", name,
			"{step}", step.Name,
		).Replace(instruction)
		lines = append(lines,
			"  - "+instruction,
			"    "+fmt.Sprintf(msg["warnReason"], plainCause(step.RollbackError)),
		)
	}
	return strings.Join(lines, "\n")
}

// plainCause haalt het technische voorvoegsel "step failed: stap <naam>: " van een
// adapterfout af (bv. "step failed: stap delete: geweigerd" -> "geweigerd"). Staat het
// voorvoegsel er niet, dan komt de getrimde tekst ongewijzigd terug.
func plainCause(s string) string {
	rest, ok := strings.CutPrefix(s, adapters.ErrStepFailed.Error()+": stap ")
	if !ok {
		return strings.TrimSpace(s)
	}
	if _, after, found := strings.Cut(rest, ": "); found {
		return strings.TrimSpace(after)
	}
	return strings.TrimSpace(s)
}

// configSecrets geeft de geheime waarden die uit de uitvoer gemaskeerd moeten
// worden, uitsluitend om te maskeren (nooit om te tonen):
//   - admin.password_ref "env:VAR": getenv("VAR") (als niet leeg);
//   - admin.password_ref "file:PAD": de inhoud van readFile("PAD") met
//     strings.TrimSpace (als de inhoud niet leeg is; een leesfout wordt genegeerd);
//   - admin.password_ref "secret:NAAM" of een andere vorm: niets (die waarde wordt
//     hier niet ontsleuteld);
//   - altijd getenv(installMasterKeyEnv) als die niet leeg is.
//
// Geen lege strings en geen dubbelen in het resultaat; volgorde: eerst de waarde
// uit de verwijzing, dan de hoofdsleutel.
func configSecrets(cfg installConfig, getenv func(string) string, readFile func(string) ([]byte, error)) []string {
	var out []string
	seen := make(map[string]bool)
	add := func(v string) {
		if v == "" || seen[v] {
			return
		}
		seen[v] = true
		out = append(out, v)
	}

	ref := cfg.Admin.PasswordRef
	switch {
	case strings.HasPrefix(ref, "env:"):
		add(getenv(strings.TrimPrefix(ref, "env:")))
	case strings.HasPrefix(ref, "file:"):
		if data, err := readFile(strings.TrimPrefix(ref, "file:")); err == nil {
			add(strings.TrimSpace(string(data)))
		}
	}

	add(getenv(installMasterKeyEnv))
	return out
}
