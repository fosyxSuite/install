package adapters

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestPersistentFakeRemembersContainersAcrossInstances(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), FakeHostFile)
	a := NewPersistentFake(Scenario{}, path)
	if err := a.CreateLXC(ctx, LXCSpec{VMID: 100}); err != nil {
		t.Fatal(err)
	}
	if err := a.StartLXC(ctx, 100); err != nil {
		t.Fatal(err)
	}

	b := NewPersistentFake(Scenario{}, path)
	if st, ok, err := b.StatusLXC(ctx, 100); err != nil || !ok || st != "running" {
		t.Fatalf("status = %q %v %v", st, ok, err)
	}
	if err := b.StopLXC(ctx, 100); err != nil {
		t.Fatal(err)
	}
	if err := b.DeleteLXC(ctx, 100); err != nil {
		t.Fatal(err)
	}

	c := NewPersistentFake(Scenario{}, path)
	if _, ok, _ := c.StatusLXC(ctx, 100); ok {
		t.Error("container hoort na verwijderen weg te zijn")
	}
}

func TestPersistentFakeIgnoresBrokenFileAndFailedCalls(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), FakeHostFile)
	if err := os.WriteFile(path, []byte("kapot"), 0o600); err != nil {
		t.Fatal(err)
	}
	f := NewPersistentFake(Scenario{Fail: map[string]string{StepStart: "geweigerd"}}, path)
	if _, ok, _ := f.StatusLXC(ctx, 100); ok {
		t.Fatal("kapot bestand telt als leeg")
	}
	if err := f.CreateLXC(ctx, LXCSpec{VMID: 100}); err != nil {
		t.Fatal(err)
	}
	if err := f.StartLXC(ctx, 100); err == nil {
		t.Fatal("start moet falen")
	}
	g := NewPersistentFake(Scenario{}, path)
	if st, ok, _ := g.StatusLXC(ctx, 100); !ok || st != "stopped" {
		t.Errorf("status na mislukte start = %q %v", st, ok)
	}
}

func TestFakeStatusLXCDoesNotRecordCalls(t *testing.T) {
	f := NewFakeProxmox(Scenario{})
	f.AddExisting(7, "running")
	if st, ok, err := f.StatusLXC(context.Background(), 7); err != nil || !ok || st != "running" {
		t.Errorf("status = %q %v %v", st, ok, err)
	}
	if _, ok, _ := f.StatusLXC(context.Background(), 8); ok {
		t.Error("onbekende container bestaat niet")
	}
	if len(f.Calls()) != 0 {
		t.Errorf("calls = %v", f.Calls())
	}
}

func TestNewSetFakeWithStatePathIsPersistent(t *testing.T) {
	path := filepath.Join(t.TempDir(), FakeHostFile)
	set, err := NewSet(AdapterFake, Scenario{}, RealConfig{FakeStatePath: path})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := set.Proxmox.(*PersistentFake); !ok {
		t.Fatalf("Proxmox = %T", set.Proxmox)
	}
	if err := set.Proxmox.CreateLXC(context.Background(), LXCSpec{VMID: 100}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("statusbestand ontbreekt: %v", err)
	}
}
