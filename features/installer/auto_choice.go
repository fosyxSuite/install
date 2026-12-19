package installer

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"fosyxinstaller/features/adapters"
)

// Vaste keuzes van de automatische flow.
const (
	AutoBridge       = "vmbr0"
	AutoName         = "fosyx-core"
	AutoTemplateName = "debian-12"
	AutoFirstVMID    = 100
	// AutoMinFreeBytes is de minimale vrije ruimte van de gekozen opslag (8 GB).
	AutoMinFreeBytes = int64(8) << 30
	// TemplateFile is het Debian 12-template dat de installer gebruikt.
	TemplateFile = "debian-12-standard_12.7-1_amd64.tar.zst"
)

// TemplateVolID is de volume-naam van het template op opslag storage.
func TemplateVolID(storage string) string {
	return storage + ":vztmpl/" + TemplateFile
}

// AutoChoice zijn de waarden die de installer zelf kiest. Bevat nooit wachtwoorden.
type AutoChoice struct {
	Node     string `json:"node"`
	Storage  string `json:"storage"`
	Bridge   string `json:"bridge"`
	VMID     int    `json:"vmid"`
	Name     string `json:"name"`
	Template string `json:"template"`
	IPv4     string `json:"ipv4"` // altijd "dhcp"
	IPv6     bool   `json:"ipv6"` // altijd false
}

// ChooseStorage geeft de naam van de eerste opslag (volgorde van de lijst) die
// Active is, "rootdir" in Content heeft en minstens needBytes vrij heeft.
// Geen geschikte opslag: een fout met per opslag de reden, gescheiden door "; ",
// bv. `opslag local: geen rootdir; opslag data: 2 GB vrij, 8 GB nodig`.
// Een lege lijst: "geen opslag gevonden op de host".
func ChooseStorage(storages []adapters.Storage, needBytes int64) (string, error) {
	if len(storages) == 0 {
		return "", fmt.Errorf("geen opslag gevonden op de host")
	}
	redenen := make([]string, 0, len(storages))
	for _, s := range storages {
		hasRootdir := false
		for _, c := range s.Content {
			if c == "rootdir" {
				hasRootdir = true
				break
			}
		}
		switch {
		case !s.Active:
			redenen = append(redenen, fmt.Sprintf("opslag %s: niet actief", s.Name))
		case !hasRootdir:
			redenen = append(redenen, fmt.Sprintf("opslag %s: geen rootdir", s.Name))
		case s.FreeBytes < needBytes:
			redenen = append(redenen, fmt.Sprintf("opslag %s: %d GB vrij, %d GB nodig", s.Name, s.FreeBytes>>30, needBytes>>30))
		default:
			return s.Name, nil
		}
	}
	return "", fmt.Errorf("%s", strings.Join(redenen, "; "))
}

// ChooseBridge geeft AutoBridge als die in de lijst staat. Anders een fout
// "bridge vmbr0 ontbreekt; aanwezig: vmbr1, vmbr2" (of "aanwezig: geen").
func ChooseBridge(bridges []adapters.Bridge) (string, error) {
	namen := make([]string, 0, len(bridges))
	for _, b := range bridges {
		if b.Name == AutoBridge {
			return AutoBridge, nil
		}
		namen = append(namen, b.Name)
	}
	lijst := "geen"
	if len(namen) > 0 {
		lijst = strings.Join(namen, ", ")
	}
	return "", fmt.Errorf("bridge %s ontbreekt; aanwezig: %s", AutoBridge, lijst)
}

// LowestFreeVMID geeft het laagste ID >= AutoFirstVMID dat niet in used staat.
func LowestFreeVMID(used []int) int {
	taken := make(map[int]bool, len(used))
	for _, id := range used {
		taken[id] = true
	}
	id := AutoFirstVMID
	for taken[id] {
		id++
	}
	return id
}

// NeedsTemplateDownload is true als geen enkele volume-naam in have (bv.
// "local:vztmpl/debian-12-standard_12.7-1_amd64.tar.zst") "vztmpl/debian-12" bevat.
func NeedsTemplateDownload(have []string) bool {
	for _, name := range have {
		if strings.Contains(name, "vztmpl/debian-12") {
			return false
		}
	}
	return true
}

// BuildAutoChoice combineert de keuzes: node, storages, bridges, usedVMIDs en
// needBytes. Controleert eerst opslag en bridge (opslagfout eerst), zodat er
// niets is aangemaakt bij een fout. Zet Name=AutoName, Bridge, IPv4="dhcp",
// IPv6=false, VMID=LowestFreeVMID(used), Template=AutoTemplateName.
func BuildAutoChoice(node string, storages []adapters.Storage, bridges []adapters.Bridge, usedVMIDs []int, needBytes int64) (AutoChoice, error) {
	storage, err := ChooseStorage(storages, needBytes)
	if err != nil {
		return AutoChoice{}, err
	}
	bridge, err := ChooseBridge(bridges)
	if err != nil {
		return AutoChoice{}, err
	}
	return AutoChoice{
		Node:     node,
		Storage:  storage,
		Bridge:   bridge,
		VMID:     LowestFreeVMID(usedVMIDs),
		Name:     AutoName,
		Template: AutoTemplateName,
		IPv4:     "dhcp",
		IPv6:     false,
	}, nil
}

// ResolveChoice maakt de keuze voor een run uit de hostfeiten f. Waarden die de
// gebruiker al gaf (storage, bridge, name; lege string = niet gegeven) gaan voor en
// worden niet gecontroleerd. De rest kiest hij:
//   - storage ontbreekt: ChooseStorage(f.Storages, AutoMinFreeBytes);
//   - bridge ontbreekt: ChooseBridge(f.Bridges);
//   - name ontbreekt: AutoName; VMID = LowestFreeVMID(f.UsedVMIDs); Node = f.Node;
//     Template = TemplateFile; IPv4 "dhcp"; IPv6 false.
//
// Falen opslag én bridge, dan geeft hij ÉÉN fout met beide meldingen onder elkaar
// (opslagmelding eerst, gescheiden door "\n"), zodat elke opslag en bridge met zijn
// reden genoemd wordt. Er wordt niets aangemaakt.
func ResolveChoice(f adapters.HostFacts, storage, bridge, name string) (AutoChoice, error) {
	var fouten []string

	if storage == "" {
		s, err := ChooseStorage(f.Storages, AutoMinFreeBytes)
		if err != nil {
			fouten = append(fouten, err.Error())
		}
		storage = s
	}

	if bridge == "" {
		b, err := ChooseBridge(f.Bridges)
		if err != nil {
			fouten = append(fouten, err.Error())
		}
		bridge = b
	}

	if len(fouten) > 0 {
		return AutoChoice{}, fmt.Errorf("%s", strings.Join(fouten, "\n"))
	}

	if name == "" {
		name = AutoName
	}

	return AutoChoice{
		Node:     f.Node,
		Storage:  storage,
		Bridge:   bridge,
		VMID:     LowestFreeVMID(f.UsedVMIDs),
		Name:     name,
		Template: TemplateFile,
		IPv4:     "dhcp",
		IPv6:     false,
	}, nil
}

// FormatChoiceLine is de ene voortgangsregel vóór het aanmaken:
// "keuze: node=<node> opslag=<opslag> bridge=<bridge> id=<id> naam=<naam> template=<template>".
func FormatChoiceLine(c AutoChoice) string {
	return fmt.Sprintf("keuze: node=%s opslag=%s bridge=%s id=%d naam=%s template=%s",
		c.Node, c.Storage, c.Bridge, c.VMID, c.Name, c.Template)
}

// FormatChoiceLines geeft de voortgangsregels met de gekozen waarden, één per
// regel, in deze volgorde: "node: X", "opslag: X", "bridge: X",
// "container-id: N", "naam: X", "template: X", "netwerk: DHCP, alleen IPv4".
func FormatChoiceLines(c AutoChoice) []string {
	return []string{
		"node: " + c.Node,
		"opslag: " + c.Storage,
		"bridge: " + c.Bridge,
		"container-id: " + strconv.Itoa(c.VMID),
		"naam: " + c.Name,
		"template: " + c.Template,
		"netwerk: DHCP, alleen IPv4",
	}
}

// ChoiceJSON geeft c als JSON-bytes met de sleutels node, storage, bridge,
// vmid, name, template, ipv4, ipv6 (de json-tags van AutoChoice).
func ChoiceJSON(c AutoChoice) ([]byte, error) {
	return json.Marshal(c)
}
