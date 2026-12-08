package adapters

import (
	"context"
	"testing"
)

func TestBuiltinNoBridgeAndNoStorageScenarios(t *testing.T) {
	ctx := context.Background()
	sc, err := LoadScenarioRef("geen-bridge")
	if err != nil {
		t.Fatal(err)
	}
	br, err := NewFakeProxmox(sc).Bridges(ctx)
	if err != nil || len(br) != 0 {
		t.Fatalf("bridges = %v, %v", br, err)
	}
	sc, _ = LoadScenarioRef("geen-opslag")
	st, err := NewFakeProxmox(sc).Storages(ctx)
	if err != nil || len(st) != 0 {
		t.Fatalf("storages = %v, %v", st, err)
	}
}

func TestScenarioJSONEmptyListsAreNotDefaults(t *testing.T) {
	ctx := context.Background()
	sc, err := ParseScenario([]byte(`{"bridges":[],"storages":[]}`))
	if err != nil {
		t.Fatal(err)
	}
	f := NewFakeProxmox(sc)
	if br, _ := f.Bridges(ctx); len(br) != 0 {
		t.Fatalf("bridges = %v", br)
	}
	if st, _ := f.Storages(ctx); len(st) != 0 {
		t.Fatalf("storages = %v", st)
	}
}

func TestScenarioWithoutListsKeepsDefaults(t *testing.T) {
	ctx := context.Background()
	sc, err := ParseScenario([]byte(`{"version":"7.4"}`))
	if err != nil {
		t.Fatal(err)
	}
	f := NewFakeProxmox(sc)
	if br, _ := f.Bridges(ctx); len(br) != 1 || br[0].Name != "vmbr0" {
		t.Fatalf("bridges = %v", br)
	}
	if st, _ := f.Storages(ctx); len(st) != 2 {
		t.Fatalf("storages = %v", st)
	}
}
