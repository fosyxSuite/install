package adapters

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func newHostPG(t *testing.T, path string, sc Scenario) *HostPostgres {
	t.Helper()
	h, err := NewHostPostgres(NewPersistentFake(sc, path), 100, sc)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestHostPostgresPersistsCoreDBAndDeletes(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), FakeHostFile)
	h := newHostPG(t, path, Scenario{})
	if ok, _, err := h.Exists(ctx, "core-db"); ok || err != nil {
		t.Fatalf("exists voor aanmaken: %v %v", ok, err)
	}
	if err := h.Create(ctx, PostgresSpec{VMID: 101}); err != nil {
		t.Fatal(err)
	}
	h2 := newHostPG(t, path, Scenario{})
	if ok, vmid, _ := h2.Exists(ctx, "core-db"); !ok || vmid != 101 {
		t.Fatalf("na herladen: %v %d", ok, vmid)
	}
	addr, err := h2.Address(ctx, 101)
	if err != nil || !strings.HasPrefix(addr, "10.0.0.") {
		t.Fatalf("adres %q %v", addr, err)
	}
	if err := h2.Delete(ctx, 101); err != nil {
		t.Fatal(err)
	}
	if ok, _, _ := newHostPG(t, path, Scenario{}).Exists(ctx, "core-db"); ok {
		t.Errorf("core-db staat nog in het bestand")
	}
}

func TestHostPostgresScenarios(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	fail := Scenario{Name: "database-faalt", Fail: map[string]string{StepDatabase: "database kon niet worden ingericht"}}
	if _, _, err := newHostPG(t, filepath.Join(dir, "a.json"), fail).Exists(ctx, "core-db"); err == nil {
		t.Errorf("Exists moet falen")
	}
	bad := newHostPG(t, filepath.Join(dir, "b.json"), Scenario{Name: "dbm-installatie-mislukt"})
	if err := bad.Install(ctx, 101, "pw", "10.0.0.0/24"); err == nil {
		t.Errorf("Install moet falen")
	}
	slow := newHostPG(t, filepath.Join(dir, "c.json"), Scenario{Name: "dbm-nooit-klaar"})
	err := slow.WaitReady(ctx, 101, 20*time.Millisecond)
	if err == nil || !strings.Contains(err.Error(), "time-out") {
		t.Errorf("WaitReady: %v", err)
	}
}
