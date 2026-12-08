package plan

import (
	"errors"
	"fmt"
	"strings"

	"fosyxinstaller/features/adapters"
)

// MinFreeBytes is de minimale vrije ruimte van de gekozen opslag (8 GB).
const MinFreeBytes int64 = 8 << 30

// ErrChoice: de gekozen opslag of bridge past niet bij de host (exitcode 1, via adapters.ExitCode).
var ErrChoice = errors.New("ongeldige keuze")

// CheckKeuzesZonderHost doet hetzelfde als CheckKeuzes, maar een lege Opslag of Bridge telt NIET als
// ontbrekend (die worden pas na het opvragen bij de host beoordeeld). Gebruik een kopie van k waarin lege
// Opslag/Bridge tijdelijk "-" worden en roep CheckKeuzes aan.
func CheckKeuzesZonderHost(k Keuzes) error {
	if k.Opslag == "" {
		k.Opslag = "-"
	}
	if k.Bridge == "" {
		k.Bridge = "-"
	}
	return CheckKeuzes(k)
}

// CheckStorage controleert de gekozen opslag `name` tegen de lijst van de host. Fouten wikkelen ErrChoice
// (fmt.Errorf("%w: ...", ErrChoice)).
//   - Bestaat niet: `opslag "x" bestaat niet op de host; beschikbare opslag: local-lvm (100.0 GB vrij), local (40.0 GB vrij)`
//     (gebruik FormatStorages; lege lijst: `beschikbare opslag: geen`).
//   - Minder dan MinFreeBytes vrij: `opslag "klein" heeft te weinig vrije ruimte: 5.0 GB vrij, minimaal 8 GB nodig`
//     (GB = bytes / 2^30, één decimaal, "%.1f GB"). Precies MinFreeBytes is genoeg.
func CheckStorage(name string, storages []adapters.Storage) error {
	for _, s := range storages {
		if s.Name != name {
			continue
		}
		if s.FreeBytes < MinFreeBytes {
			return fmt.Errorf("%w: opslag %q heeft te weinig vrije ruimte: %.1f GB vrij, minimaal %.0f GB nodig",
				ErrChoice, name, float64(s.FreeBytes)/(1<<30), float64(MinFreeBytes)/(1<<30))
		}
		return nil
	}
	return fmt.Errorf("%w: opslag %q bestaat niet op de host; beschikbare opslag: %s",
		ErrChoice, name, FormatStorages(storages))
}

// CheckBridge controleert dat bridge `name` in de lijst staat. Anders ErrChoice:
// `bridge "x" bestaat niet op de host; beschikbare bridges: vmbr0` (namen met ", " gescheiden;
// lege lijst: `beschikbare bridges: geen`).
func CheckBridge(name string, bridges []adapters.Bridge) error {
	namen := make([]string, 0, len(bridges))
	for _, b := range bridges {
		if b.Name == name {
			return nil
		}
		namen = append(namen, b.Name)
	}
	lijst := "geen"
	if len(namen) > 0 {
		lijst = strings.Join(namen, ", ")
	}
	return fmt.Errorf("%w: bridge %q bestaat niet op de host; beschikbare bridges: %s", ErrChoice, name, lijst)
}

// FormatStorages geeft `naam (100.0 GB vrij)` per opslag, gescheiden met ", "; lege lijst => "geen".
func FormatStorages(storages []adapters.Storage) string {
	if len(storages) == 0 {
		return "geen"
	}
	delen := make([]string, 0, len(storages))
	for _, s := range storages {
		gb := float64(s.FreeBytes) / float64(1<<30)
		delen = append(delen, fmt.Sprintf("%s (%.1f GB vrij)", s.Name, gb))
	}
	return strings.Join(delen, ", ")
}

// SuggestStorage geeft de eerste opslag in lijstvolgorde die Active is, "rootdir" in Content heeft en
// minstens MinFreeBytes vrij heeft. Geen geschikte: ("", false).
func SuggestStorage(storages []adapters.Storage) (string, bool) {
	for _, s := range storages {
		if !s.Active || s.FreeBytes < MinFreeBytes {
			continue
		}
		rootdir := false
		for _, c := range s.Content {
			if c == "rootdir" {
				rootdir = true
				break
			}
		}
		if rootdir {
			return s.Name, true
		}
	}
	return "", false
}

// SuggestBridge geeft de eerste bridge uit de lijst; lege lijst: ("", false).
func SuggestBridge(bridges []adapters.Bridge) (string, bool) {
	if len(bridges) == 0 {
		return "", false
	}
	return bridges[0].Name, true
}

// CheckHostChoices beoordeelt k.Opslag en k.Bridge tegen de gegevens van de host; geeft nil of de eerste fout.
//  1. Ontbreken Opslag en/of Bridge (leeg): ErrUsage-fout (fmt.Errorf("%w: ...", adapters.ErrUsage), exit 2):
//     `ontbrekende keuze: --storage (voorstel: --storage local-lvm), --bridge (voorstel: --bridge vmbr0)`;
//     alleen de ontbrekende worden genoemd, in de volgorde storage, bridge. Is er geen geschikte optie,
//     laat dan het voorstel weg en gebruik ErrChoice (exit 1) met `geen geschikte opslag; beschikbare opslag: ...`
//     (of `geen bridge beschikbaar; beschikbare bridges: geen`).
//  2. Anders CheckStorage en daarna CheckBridge.
func CheckHostChoices(k Keuzes, storages []adapters.Storage, bridges []adapters.Bridge) error {
	voorstelOpslag, heeftOpslag := SuggestStorage(storages)
	voorstelBridge, heeftBridge := SuggestBridge(bridges)

	var ontbrekend []string
	if k.Opslag == "" {
		if !heeftOpslag {
			return fmt.Errorf("%w: geen geschikte opslag; beschikbare opslag: %s", ErrChoice, FormatStorages(storages))
		}
		ontbrekend = append(ontbrekend, "--storage (voorstel: --storage "+voorstelOpslag+")")
	}
	if k.Bridge == "" {
		if !heeftBridge {
			return fmt.Errorf("%w: geen bridge beschikbaar; beschikbare bridges: geen", ErrChoice)
		}
		ontbrekend = append(ontbrekend, "--bridge (voorstel: --bridge "+voorstelBridge+")")
	}
	if len(ontbrekend) > 0 {
		return fmt.Errorf("%w: ontbrekende keuze: %s", adapters.ErrUsage, strings.Join(ontbrekend, ", "))
	}

	if err := CheckStorage(k.Opslag, storages); err != nil {
		return err
	}
	return CheckBridge(k.Bridge, bridges)
}
