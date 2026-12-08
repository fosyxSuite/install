package plan

import (
	"errors"
	"strings"
	"testing"

	"fosyxinstaller/features/adapters"
)

func hostStorages() []adapters.Storage {
	return []adapters.Storage{
		{Name: "klein", Content: []string{"rootdir"}, FreeBytes: 5 << 30, Active: true},
		{Name: "uit", Content: []string{"rootdir"}, FreeBytes: 50 << 30, Active: false},
		{Name: "iso", Content: []string{"iso"}, FreeBytes: 50 << 30, Active: true},
		{Name: "local-lvm", Content: []string{"rootdir", "images"}, FreeBytes: 100 << 30, Active: true},
		{Name: "local", Content: []string{"vztmpl"}, FreeBytes: 40 << 30, Active: true},
	}
}

func hostBridges() []adapters.Bridge {
	return []adapters.Bridge{{Name: "vmbr0"}, {Name: "vmbr1"}}
}

func TestCheckStorage(t *testing.T) {
	st := hostStorages()
	st = append(st, adapters.Storage{Name: "exact", FreeBytes: MinFreeBytes, Active: true})
	if err := CheckStorage("local-lvm", st); err != nil {
		t.Errorf("bestaande opslag: %v", err)
	}
	if err := CheckStorage("exact", st); err != nil {
		t.Errorf("precies 8 GB is genoeg: %v", err)
	}
	err := CheckStorage("nep", st)
	if !errors.Is(err, ErrChoice) || !strings.Contains(err.Error(), "local-lvm (100.0 GB vrij)") || !strings.Contains(err.Error(), "local (40.0 GB vrij)") {
		t.Errorf("onbekend: %v", err)
	}
	err = CheckStorage("klein", st)
	if !errors.Is(err, ErrChoice) || !strings.Contains(err.Error(), "5.0 GB") || !strings.Contains(err.Error(), "8 GB") {
		t.Errorf("te weinig ruimte: %v", err)
	}
	if err := CheckStorage("x", nil); err == nil || !strings.Contains(err.Error(), "geen") {
		t.Errorf("lege lijst: %v", err)
	}
	if adapters.ExitCode(CheckStorage("nep", st)) != 1 {
		t.Error("exitcode moet 1 zijn")
	}
}

func TestCheckBridge(t *testing.T) {
	if err := CheckBridge("vmbr1", hostBridges()); err != nil {
		t.Errorf("bestaand: %v", err)
	}
	err := CheckBridge("vmbr9", hostBridges())
	if !errors.Is(err, ErrChoice) || !strings.Contains(err.Error(), "vmbr0, vmbr1") {
		t.Errorf("onbekend: %v", err)
	}
	if err := CheckBridge("vmbr0", nil); err == nil || !strings.Contains(err.Error(), "geen") {
		t.Errorf("lege lijst: %v", err)
	}
}

func TestSuggest(t *testing.T) {
	if s, ok := SuggestStorage(hostStorages()); !ok || s != "local-lvm" {
		t.Errorf("opslagvoorstel %q %v", s, ok)
	}
	if _, ok := SuggestStorage(hostStorages()[:3]); ok {
		t.Error("geen geschikte opslag verwacht")
	}
	if b, ok := SuggestBridge(hostBridges()); !ok || b != "vmbr0" {
		t.Errorf("bridgevoorstel %q %v", b, ok)
	}
	if _, ok := SuggestBridge(nil); ok {
		t.Error("lege lijst geeft geen voorstel")
	}
}

func TestCheckHostChoices(t *testing.T) {
	k := Keuzes{Opslag: "local-lvm", Bridge: "vmbr0"}
	if err := CheckHostChoices(k, hostStorages(), hostBridges()); err != nil {
		t.Errorf("geldig: %v", err)
	}
	err := CheckHostChoices(Keuzes{}, hostStorages(), hostBridges())
	if adapters.ExitCode(err) != 2 || !strings.Contains(err.Error(), "--storage local-lvm") || !strings.Contains(err.Error(), "--bridge vmbr0") {
		t.Errorf("beide ontbreken: %v", err)
	}
	err = CheckHostChoices(Keuzes{Opslag: "local-lvm"}, hostStorages(), hostBridges())
	if adapters.ExitCode(err) != 2 || strings.Contains(err.Error(), "--storage") || !strings.Contains(err.Error(), "--bridge vmbr0") {
		t.Errorf("alleen bridge ontbreekt: %v", err)
	}
	err = CheckHostChoices(Keuzes{Bridge: "vmbr0"}, nil, hostBridges())
	if adapters.ExitCode(err) != 1 || !errors.Is(err, ErrChoice) {
		t.Errorf("geen geschikte opslag: %v", err)
	}
	if err := CheckHostChoices(Keuzes{Opslag: "nep", Bridge: "vmbr0"}, hostStorages(), hostBridges()); !errors.Is(err, ErrChoice) {
		t.Errorf("onbekende opslag: %v", err)
	}
	if err := CheckHostChoices(Keuzes{Opslag: "local-lvm", Bridge: "nep"}, hostStorages(), hostBridges()); !errors.Is(err, ErrChoice) {
		t.Errorf("onbekende bridge: %v", err)
	}
}
