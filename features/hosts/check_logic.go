package hosts

import (
	"fmt"
	"fosyxinstaller/features/adapters"
	"strings"
)

// JudgeVersion beoordeelt de Proxmox-versietekst. Naam CheckVersion.
// Gebruik adapters.CheckVersion(v): nil -> OutcomePass met Message
// "Proxmox-versie <v>" en lege Advice; fout (te oud of onleesbaar) -> OutcomeFail,
// Message = de tekst van de fout, Advice = "Werk Proxmox bij naar versie 8.0 of nieuwer."
// (gebruik adapters.MinProxmoxMajor in de tekst).
func JudgeVersion(v string) Check {
	if err := adapters.CheckVersion(v); err != nil {
		return Check{
			Name:    CheckVersion,
			Outcome: OutcomeFail,
			Message: err.Error(),
			Advice:  fmt.Sprintf("Werk Proxmox bij naar versie %d.0 of nieuwer.", adapters.MinProxmoxMajor),
		}
	}
	return Check{
		Name:    CheckVersion,
		Outcome: OutcomePass,
		Message: "Proxmox-versie " + v,
		Advice:  "",
	}
}

// JudgePrivileges beoordeelt de rechten van het token. Naam CheckPrivileges.
// Alles aanwezig (adapters.MissingPrivileges(have) leeg) -> OutcomePass, Advice leeg.
// Anders OutcomeFail; Message noemt de ontbrekende rechten ("Ontbrekende rechten: A, B");
// Advice noemt dezelfde rechten en hoe ze toe te voegen, bv.
// "Geef het API-token de rechten A, B op pad / (Proxmox: Datacenter > Permissions > Add >
// API Token Permission, pad /, kies een rol met deze rechten)."
func JudgePrivileges(have []string) Check {
	missing := adapters.MissingPrivileges(have)
	if len(missing) == 0 {
		return Check{
			Name:    CheckPrivileges,
			Outcome: OutcomePass,
			Message: "Alle vereiste rechten zijn aanwezig.",
			Advice:  "",
		}
	}
	list := strings.Join(missing, ", ")
	return Check{
		Name:    CheckPrivileges,
		Outcome: OutcomeFail,
		Message: "Ontbrekende rechten: " + list,
		Advice:  "Geef het API-token de rechten " + list + " op pad / (Proxmox: Datacenter > Permissions > Add > API Token Permission, pad /, kies een rol met deze rechten).",
	}
}

// JudgeStorage beoordeelt de opslag. Naam CheckStorage. Alleen opslag die Active is en
// "rootdir" in Content heeft telt. Geen enkele: OutcomeFail, Advice "Voeg in Proxmox opslag
// toe die containers kan bevatten (inhoud rootdir)." Anders telt de grootste FreeBytes:
// < StorageFailBytes -> OutcomeFail; < StorageWarnBytes -> OutcomeWarn; anders OutcomePass.
// Message noemt de opslagnaam en de vrije ruimte in GB; bij waarschuwing/mislukt een Advice
// om ruimte vrij te maken of andere opslag te kiezen.
func JudgeStorage(storages []adapters.Storage) Check {
	var best *adapters.Storage
	for i := range storages {
		s := &storages[i]
		if !s.Active {
			continue
		}
		hasRootdir := false
		for _, c := range s.Content {
			if c == "rootdir" {
				hasRootdir = true
				break
			}
		}
		if !hasRootdir {
			continue
		}
		if best == nil || s.FreeBytes > best.FreeBytes {
			best = s
		}
	}

	if best == nil {
		return Check{
			Name:    CheckStorage,
			Outcome: OutcomeFail,
			Message: "geen actieve opslag die containers kan bevatten",
			Advice:  "Voeg in Proxmox opslag toe die containers kan bevatten (inhoud rootdir).",
		}
	}

	gb := float64(best.FreeBytes) / float64(1<<30)
	msg := fmt.Sprintf("opslag %q heeft %.1f GB vrije ruimte", best.Name, gb)

	switch {
	case best.FreeBytes < StorageFailBytes:
		return Check{
			Name:    CheckStorage,
			Outcome: OutcomeFail,
			Message: msg,
			Advice:  fmt.Sprintf("Maak ruimte vrij op opslag %q of kies andere opslag met meer vrije ruimte.", best.Name),
		}
	case best.FreeBytes < StorageWarnBytes:
		return Check{
			Name:    CheckStorage,
			Outcome: OutcomeWarn,
			Message: msg,
			Advice:  fmt.Sprintf("Maak ruimte vrij op opslag %q of kies andere opslag met meer vrije ruimte.", best.Name),
		}
	default:
		return Check{
			Name:    CheckStorage,
			Outcome: OutcomePass,
			Message: msg,
		}
	}
}

// JudgeBridges beoordeelt de netwerkbridges. Naam CheckNetwork. Geen bridge:
// OutcomeFail, Advice "Maak een netwerkbridge (bv. vmbr0) in Proxmox." Anders
// OutcomePass met Message die de namen noemt, gescheiden door ", ".
func JudgeBridges(bridges []adapters.Bridge) Check {
	if len(bridges) == 0 {
		return Check{
			Name:    CheckNetwork,
			Outcome: OutcomeFail,
			Message: "geen netwerkbridge gevonden",
			Advice:  "Maak een netwerkbridge (bv. vmbr0) in Proxmox.",
		}
	}
	names := make([]string, 0, len(bridges))
	for _, b := range bridges {
		names = append(names, b.Name)
	}
	return Check{
		Name:    CheckNetwork,
		Outcome: OutcomePass,
		Message: strings.Join(names, ", "),
	}
}

// FailedCheck maakt een mislukte controle voor een opvraging die zelf een fout gaf:
// Message "Opvragen mislukt: <fout>", Advice "Controleer de verbinding en het token van de host
// en probeer opnieuw."
func FailedCheck(name string, err error) Check {
	return Check{
		Name:    name,
		Outcome: OutcomeFail,
		Message: fmt.Sprintf("Opvragen mislukt: %v", err),
		Advice:  "Controleer de verbinding en het token van de host en probeer opnieuw.",
	}
}

// Summarize geeft OutcomeFail als minstens één controle OutcomeFail heeft; anders
// OutcomeWarn als minstens één OutcomeWarn heeft; anders OutcomePass (ook bij lege lijst).
func Summarize(checks []Check) string {
	result := OutcomePass
	for _, c := range checks {
		switch c.Outcome {
		case OutcomeFail:
			return OutcomeFail
		case OutcomeWarn:
			result = OutcomeWarn
		}
	}
	return result
}
