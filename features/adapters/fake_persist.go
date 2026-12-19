package adapters

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
)

// FakeHostFile is de bestandsnaam waarin de nephost zijn containers onthoudt
// (naast de database). Verwijder een regel of het bestand om een container op de
// nephost te "verwijderen". Formaat: {"100":"running"} voor VMID-containers en
// onder de sleutel "containers" de containers op naam:
// {"containers":{"core":{"spec":{...},"status":"running"}}}.
// Verder mogen de sleutels "node", "storages", "bridges" en "templates" de hostfeiten
// zetten (zie HostFacts); die blijven bij het bewaren behouden.
const FakeHostFile = "fake-host.json"

// hostExtraKeys zijn de sleutels van fake-host.json die geen container zijn.
var hostExtraKeys = map[string]bool{"node": true, "storages": true, "bridges": true, "templates": true}

// PersistentFake is een FakeProxmox die zijn containers na elke wijziging in een
// JSON-bestand bewaart en bij het maken weer inleest. Zo blijft de nephost bestaan
// tussen aparte `app`-aanroepen, zoals een echte host.
type PersistentFake struct {
	*FakeProxmox
	path  string
	extra map[string]json.RawMessage // hostfeiten uit het bestand (hostExtraKeys)
}

// NewPersistentFake maakt een nephost met de containers uit het bestand (als dat
// bestaat en leesbaar is; een kapot bestand telt als leeg).
func NewPersistentFake(sc Scenario, path string) *PersistentFake {
	p := &PersistentFake{FakeProxmox: NewFakeProxmox(sc), path: path, extra: map[string]json.RawMessage{}}
	p.load()
	return p
}

func (p *PersistentFake) load() {
	data, err := os.ReadFile(p.path)
	if err != nil {
		return
	}
	var raw map[string]json.RawMessage
	if json.Unmarshal(data, &raw) != nil {
		return
	}
	for key, val := range raw {
		if key == "containers" {
			p.loadNamed(val)
			continue
		}
		if hostExtraKeys[key] {
			p.extra[key] = val
			continue
		}
		var state string
		id, err := strconv.Atoi(key)
		if err == nil && json.Unmarshal(val, &state) == nil && (state == "running" || state == "stopped") {
			p.AddExisting(id, state)
		}
	}
}

// loadNamed leest de containers op naam (sleutel "containers").
func (p *PersistentFake) loadNamed(val json.RawMessage) {
	var named map[string]ContainerInfo
	if json.Unmarshal(val, &named) != nil {
		return
	}
	s := p.containerStore()
	s.mu.Lock()
	defer s.mu.Unlock()
	for name, info := range named {
		if info.Status == ContainerRunning || info.Status == ContainerStopped {
			s.items[name] = info
		}
	}
}

// save schrijft de containers en de hostfeiten weg (eerst naar een tijdelijk bestand, dan hernoemen).
func (p *PersistentFake) save() error {
	p.mu.Lock()
	raw := make(map[string]any, len(p.lxc)+1+len(p.extra))
	for id, state := range p.lxc {
		raw[strconv.Itoa(id)] = state
	}
	p.mu.Unlock()
	for key, val := range p.extra {
		raw[key] = val
	}
	s := p.containerStore()
	s.mu.Lock()
	named := make(map[string]ContainerInfo, len(s.items))
	for name, info := range s.items {
		named[name] = info
	}
	s.mu.Unlock()
	if len(named) > 0 {
		raw["containers"] = named
	}
	data, err := json.MarshalIndent(raw, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p.path), 0o700); err != nil {
		return err
	}
	tmp := p.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, p.path)
}

// after bewaart de toestand alleen als de aanroep slaagde.
func (p *PersistentFake) after(err error) error {
	if err != nil {
		return err
	}
	return p.save()
}

func (p *PersistentFake) CreateLXC(ctx context.Context, spec LXCSpec) error {
	return p.after(p.FakeProxmox.CreateLXC(ctx, spec))
}

func (p *PersistentFake) StartLXC(ctx context.Context, vmid int) error {
	return p.after(p.FakeProxmox.StartLXC(ctx, vmid))
}

func (p *PersistentFake) StopLXC(ctx context.Context, vmid int) error {
	return p.after(p.FakeProxmox.StopLXC(ctx, vmid))
}

func (p *PersistentFake) DeleteLXC(ctx context.Context, vmid int) error {
	return p.after(p.FakeProxmox.DeleteLXC(ctx, vmid))
}

func (p *PersistentFake) CreateContainer(ctx context.Context, spec ContainerSpec) error {
	return p.after(p.FakeProxmox.CreateContainer(ctx, spec))
}

func (p *PersistentFake) StartContainer(ctx context.Context, name string) error {
	return p.after(p.FakeProxmox.StartContainer(ctx, name))
}

func (p *PersistentFake) DeleteContainer(ctx context.Context, name string) error {
	return p.after(p.FakeProxmox.DeleteContainer(ctx, name))
}

// StatusLXC geeft de toestand van een container en of hij bestaat. Het komt niet
// in Calls en kan niet falen.
func (f *FakeProxmox) StatusLXC(ctx context.Context, vmid int) (string, bool, error) {
	state, ok := f.State(vmid)
	return state, ok, nil
}
