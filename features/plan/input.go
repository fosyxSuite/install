package plan

import (
	"bytes"
	"encoding/json"
	"fmt"
	"fosyxinstaller/features/adapters"
	"maps"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Sleutels van de invoer (gelijk aan de vlagnamen zonder --).
var InvoerSleutels = []string{"host", "storage", "bridge", "dhcp", "ip", "gateway", "name", "domain"}

// MergeInvoer voegt bestand- en vlagwaarden samen: een waarde uit flags gaat boven het bestand.
func MergeInvoer(file, flags map[string]string) map[string]string {
	out := map[string]string{}
	maps.Copy(out, file)
	maps.Copy(out, flags)
	return out
}

// ParseBestand leest een planbestand (JSON of YAML) naar sleutel -> tekstwaarde.
// Neem over uit features/cli/config_logic.go (decodeInstallConfig/readConfigObject) alleen het idee van strenge controle;
// de code is hier eigen en gebruikt alleen de standaardbibliotheek.
//   - Eerste niet-spatie teken '{' => JSON-object (encoding/json): waarden string of bool (bool => "true"/"false").
//   - Anders platte YAML: regels `sleutel: waarde`, lege regels en regels die met # beginnen overslaan,
//     ` #` commentaar achter een waarde weghalen, waarde mag tussen enkele of dubbele aanhalingstekens staan.
//     Geneste structuren of lijsten (regel begint met spatie of '-') => fout.
//   - Onbekende sleutel (niet in InvoerSleutels) => fout `onbekende sleutel "x" in het planbestand`.
//   - Ongeldige inhoud => fout met uitleg (wat is er wel verwacht). Alle fouten: fmt.Errorf("%w: ...", adapters.ErrUsage).
//
// Leeg bestand => lege map.
func ParseBestand(data []byte) (map[string]string, error) {
	out := map[string]string{}
	trimmed := bytes.TrimLeft(data, " \t\r\n")
	if len(trimmed) == 0 {
		return out, nil
	}
	bekend := func(sleutel string) error {
		if !slices.Contains(InvoerSleutels, sleutel) {
			return fmt.Errorf("%w: onbekende sleutel %q in het planbestand; toegestaan: %s",
				adapters.ErrUsage, sleutel, strings.Join(InvoerSleutels, ", "))
		}
		return nil
	}

	if trimmed[0] == '{' {
		var ruw map[string]json.RawMessage
		if err := json.Unmarshal(trimmed, &ruw); err != nil {
			return nil, fmt.Errorf("%w: ongeldig JSON-planbestand: %v (verwacht een object met tekst- of true/false-waarden)", adapters.ErrUsage, err)
		}
		sleutels := make([]string, 0, len(ruw))
		for s := range ruw {
			sleutels = append(sleutels, s)
		}
		sort.Strings(sleutels)
		for _, s := range sleutels {
			if err := bekend(s); err != nil {
				return nil, err
			}
			v := bytes.TrimSpace(ruw[s])
			if string(v) == "null" {
				return nil, fmt.Errorf("%w: ongeldige waarde voor %q: gebruik tekst of true/false, niet null", adapters.ErrUsage, s)
			}
			var tekst string
			if err := json.Unmarshal(v, &tekst); err == nil {
				out[s] = tekst
				continue
			}
			var b bool
			if err := json.Unmarshal(v, &b); err == nil {
				out[s] = strconv.FormatBool(b)
				continue
			}
			return nil, fmt.Errorf("%w: ongeldige waarde voor %q: gebruik tekst of true/false", adapters.ErrUsage, s)
		}
		return out, nil
	}

	regels := strings.Split(string(data), "\n")
	for i, regel := range regels {
		regel = strings.TrimRight(regel, "\r")
		nr := i + 1
		t := strings.TrimSpace(regel)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		if regel[0] == ' ' || regel[0] == '\t' || regel[0] == '-' {
			return nil, fmt.Errorf("%w: regel %d is ingesprongen of een lijst; het planbestand verwacht platte regels `sleutel: waarde` (geen geneste structuren of lijsten)", adapters.ErrUsage, nr)
		}
		idx := strings.IndexByte(regel, ':')
		if idx <= 0 {
			return nil, fmt.Errorf("%w: regel %d heeft geen `sleutel: waarde`-vorm (gevonden %q)", adapters.ErrUsage, nr, t)
		}
		sleutel := strings.TrimSpace(regel[:idx])
		if err := bekend(sleutel); err != nil {
			return nil, err
		}
		if _, dup := out[sleutel]; dup {
			return nil, fmt.Errorf("%w: sleutel %q staat twee keer in het planbestand", adapters.ErrUsage, sleutel)
		}
		val := strings.TrimSpace(regel[idx+1:])
		switch {
		case strings.HasPrefix(val, `"`), strings.HasPrefix(val, `'`):
			q := val[:1]
			eind := strings.Index(val[1:], q)
			if eind < 0 {
				return nil, fmt.Errorf("%w: regel %d: aanhalingsteken wordt niet afgesloten", adapters.ErrUsage, nr)
			}
			rest := strings.TrimSpace(val[eind+2:])
			if rest != "" && !strings.HasPrefix(rest, "#") {
				return nil, fmt.Errorf("%w: regel %d: tekst na de afsluitende aanhaling; zet alleen commentaar (# ...) achter de waarde", adapters.ErrUsage, nr)
			}
			val = val[1 : eind+1]
		default:
			if strings.HasPrefix(val, "#") {
				val = ""
			} else if j := strings.Index(val, " #"); j >= 0 {
				val = strings.TrimSpace(val[:j])
			}
		}
		out[sleutel] = val
	}
	return out, nil
}

// KeuzesUitInvoer zet de samengevoegde invoer om naar Keuzes: host, storage->Opslag, bridge, ip, gateway,
// name->Naam, domain->Domein; dhcp "true"/"false" (strconv.ParseBool; leeg = false). Is de dhcp-waarde ongeldig:
// fout `ongeldige waarde "x" voor dhcp: gebruik true of false` (ErrUsage). Er wordt niets aangevuld of gekozen.
func KeuzesUitInvoer(m map[string]string) (Keuzes, error) {
	k := Keuzes{
		Host:    m["host"],
		Opslag:  m["storage"],
		Bridge:  m["bridge"],
		IP:      m["ip"],
		Gateway: m["gateway"],
		Naam:    m["name"],
		Domein:  m["domain"],
	}
	v := m["dhcp"]
	if v == "" {
		return k, nil
	}
	dhcp, err := strconv.ParseBool(v)
	if err != nil {
		return Keuzes{}, fmt.Errorf("%w: ongeldige waarde %q voor dhcp: gebruik true of false", adapters.ErrUsage, v)
	}
	k.DHCP = dhcp
	return k, nil
}

// MissingFlags geeft de ontbrekende verplichte keuzes als vlagnamen, in de volgorde:
// "--host", "--storage", "--bridge", "--name", "--domain", en als DHCP uit staat en IP leeg is "--dhcp of --ip".
// Niets ontbreekt => lege (nil) slice.
func MissingFlags(k Keuzes) []string {
	var out []string
	if k.Host == "" {
		out = append(out, "--host")
	}
	if k.Opslag == "" {
		out = append(out, "--storage")
	}
	if k.Bridge == "" {
		out = append(out, "--bridge")
	}
	if k.Naam == "" {
		out = append(out, "--name")
	}
	if k.Domein == "" {
		out = append(out, "--domain")
	}
	if !k.DHCP && k.IP == "" {
		out = append(out, "--dhcp of --ip")
	}
	return out
}

// CheckKeuzes controleert eerst MissingFlags (fout `ontbrekende keuze: --name, --domain` of `ontbrekende keuze: --name`,
// ErrUsage, exitcode 2), daarna ValidateNaam, ValidateDomein en ValidateNetwerk, in die volgorde; geeft de eerste fout terug.
// Een ongeldig IP geeft dus een foutmelding met het verwachte formaat (zie ValidateIP).
func CheckKeuzes(k Keuzes) error {
	if missing := MissingFlags(k); len(missing) > 0 {
		return fmt.Errorf("%w: ontbrekende keuze: %s", adapters.ErrUsage, strings.Join(missing, ", "))
	}
	if err := ValidateNaam(k.Naam); err != nil {
		return err
	}
	if err := ValidateDomein(k.Domein); err != nil {
		return err
	}
	return ValidateNetwerk(k)
}

// FormatPlan geeft de keuzes als uitgelijnde tekst: eerste regel labels["planHeading"], daarna per keuze
// `  <label>  <waarde>` met labels uit planLabelHost, planLabelStorage, planLabelBridge, planLabelNetwork,
// planLabelGateway (alleen bij statisch IP), planLabelName, planLabelDomain; de labels worden links uitgelijnd
// op de breedste. Netwerk: bij DHCP de tekst labels["planDHCP"], anders het IP. Eindigt met een newline.
func FormatPlan(k Keuzes, labels map[string]string) string {
	type regel struct{ label, waarde string }

	netwerk := labels["planDHCP"]
	if !k.DHCP {
		netwerk = k.IP
	}

	regels := []regel{
		{labels["planLabelHost"], k.Host},
		{labels["planLabelStorage"], k.Opslag},
		{labels["planLabelBridge"], k.Bridge},
		{labels["planLabelNetwork"], netwerk},
	}
	if !k.DHCP {
		regels = append(regels, regel{labels["planLabelGateway"], k.Gateway})
	}
	regels = append(regels,
		regel{labels["planLabelName"], k.Naam},
		regel{labels["planLabelDomain"], k.Domein},
	)

	breedte := 0
	for _, r := range regels {
		if n := utf8.RuneCountInString(r.label); n > breedte {
			breedte = n
		}
	}

	var b strings.Builder
	b.WriteString(labels["planHeading"])
	b.WriteString("\n")
	for _, r := range regels {
		b.WriteString("  ")
		b.WriteString(r.label)
		b.WriteString(strings.Repeat(" ", breedte-utf8.RuneCountInString(r.label)))
		b.WriteString("  ")
		b.WriteString(r.waarde)
		b.WriteString("\n")
	}
	return b.String()
}
