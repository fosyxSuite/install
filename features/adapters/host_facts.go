package adapters

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
)

// HostFacts zijn de feiten over de gekozen Proxmox-host waaruit de installer
// zijn keuzes maakt. Bevat nooit geheimen.
type HostFacts struct {
	Node      string    `json:"node"`
	Storages  []Storage `json:"storages"`
	Bridges   []Bridge  `json:"bridges"`
	Templates []string  `json:"templates"`  // volume-namen, bv. "local:vztmpl/debian-12-standard_12.7-1_amd64.tar.zst"
	UsedVMIDs []int     `json:"used_vmids"` // ID's van bestaande containers en VM's
}

// NetworkState is de netwerktoestand van een container zoals de host hem ziet.
type NetworkState struct {
	DHCP         bool     // net0 heeft ip=dhcp
	IPv6Disabled bool     // IPv6 is uitgeschakeld in de container
	IPv6Addrs    []string // gevonden IPv6-adressen (hoort leeg te zijn)
}

// HostFactsAPI levert de hostfeiten en beheert het Debian 12-template.
// *PersistentFake voldoet eraan.
type HostFactsAPI interface {
	HostFacts(ctx context.Context) (HostFacts, error)
	// DownloadTemplate haalt template-bestand file op de opslag storage binnen en
	// geeft de volume-naam ("<storage>:vztmpl/<file>").
	DownloadTemplate(ctx context.Context, storage, file string) (string, error)
	// DeleteTemplate verwijdert een door de installer gedownload template.
	DeleteTemplate(ctx context.Context, volid string) error
}

// NetworkChecker meldt de netwerktoestand van de container op naam.
type NetworkChecker interface {
	CheckNetwork(ctx context.Context, name string) (NetworkState, error)
}

// templatesList leest de templates uit p.extra (leeg als de sleutel ontbreekt).
func (p *PersistentFake) templatesList() []string {
	list := []string{}
	if raw, ok := p.extra["templates"]; ok {
		var got []string
		if json.Unmarshal(raw, &got) == nil && got != nil {
			list = got
		}
	}
	return list
}

// setTemplates zet de lijst templates in p.extra.
func (p *PersistentFake) setTemplates(list []string) error {
	raw, err := json.Marshal(list)
	if err != nil {
		return err
	}
	if p.extra == nil {
		p.extra = map[string]json.RawMessage{}
	}
	p.extra["templates"] = raw
	return nil
}

// HostFacts geeft de feiten van de nephost (bron: p.extra uit fake-host.json,
// anders de standaardwaarden van het scenario). Registreert geen Calls.
func (p *PersistentFake) HostFacts(ctx context.Context) (HostFacts, error) {
	f := HostFacts{Node: "pve"}
	if raw, ok := p.extra["node"]; ok {
		var n string
		if json.Unmarshal(raw, &n) == nil && n != "" {
			f.Node = n
		}
	}
	if raw, ok := p.extra["storages"]; ok {
		var st []Storage
		if err := json.Unmarshal(raw, &st); err == nil {
			f.Storages = st
		}
	} else {
		st, err := p.Storages(ctx)
		if err != nil {
			return HostFacts{}, err
		}
		f.Storages = st
	}
	if raw, ok := p.extra["bridges"]; ok {
		var br []Bridge
		if err := json.Unmarshal(raw, &br); err == nil {
			f.Bridges = br
		}
	} else {
		br, err := p.Bridges(ctx)
		if err != nil {
			return HostFacts{}, err
		}
		f.Bridges = br
	}
	if f.Storages == nil {
		f.Storages = []Storage{}
	}
	if f.Bridges == nil {
		f.Bridges = []Bridge{}
	}
	f.Templates = p.templatesList()
	p.mu.Lock()
	ids := make([]int, 0, len(p.lxc))
	for id := range p.lxc {
		ids = append(ids, id)
	}
	p.mu.Unlock()
	sort.Ints(ids)
	f.UsedVMIDs = ids
	return f, nil
}

// DownloadTemplate "downloadt" een template naar de nephost: volid = storage+":vztmpl/"+file.
// Een scenario met Fail["template"] geeft die melding als fout en wijzigt niets.
// Anders wordt volid (zonder dubbelen) bewaard en teruggegeven.
func (p *PersistentFake) DownloadTemplate(ctx context.Context, storage, file string) (string, error) {
	if err := p.sc.FailureFor("template"); err != nil {
		return "", err
	}
	volid := storage + ":vztmpl/" + file
	list := p.templatesList()
	for _, t := range list {
		if t == volid {
			return volid, nil
		}
	}
	list = append(list, volid)
	if err := p.setTemplates(list); err != nil {
		return "", err
	}
	if err := p.after(nil); err != nil {
		return "", err
	}
	return volid, nil
}

// DeleteTemplate haalt volid uit de templates en bewaart de toestand.
// Staat volid er niet in: nil zonder wijziging.
func (p *PersistentFake) DeleteTemplate(ctx context.Context, volid string) error {
	list := p.templatesList()
	out := make([]string, 0, len(list))
	found := false
	for _, t := range list {
		if t == volid {
			found = true
			continue
		}
		out = append(out, t)
	}
	if !found {
		return nil
	}
	if err := p.setTemplates(out); err != nil {
		return err
	}
	return p.after(nil)
}

// CheckNetwork meldt DHCP uit de containerinstellingen; de nephost kent nooit IPv6.
// Onbekende container: fout die ErrContainerNotFound omwikkelt.
func (p *PersistentFake) CheckNetwork(ctx context.Context, name string) (NetworkState, error) {
	info, ok, err := p.GetContainer(ctx, name)
	if err != nil {
		return NetworkState{}, err
	}
	if !ok {
		return NetworkState{}, fmt.Errorf("%w: %s", ErrContainerNotFound, name)
	}
	return NetworkState{DHCP: info.Spec.DHCP, IPv6Disabled: true, IPv6Addrs: nil}, nil
}
