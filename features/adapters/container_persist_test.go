package adapters

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestContainerCallsAreRecordedAlsoWhenFailing(t *testing.T) {
	ctx := context.Background()
	want := []string{"create-container core", "start-container core", "delete-container core"}
	pm := NewFakeProxmox(Scenario{})
	_ = pm.CreateContainer(ctx, ContainerSpec{Name: "core"})
	_ = pm.StartContainer(ctx, "core")
	_ = pm.DeleteContainer(ctx, "core")
	if !reflect.DeepEqual(pm.Calls(), want) {
		t.Fatalf("calls %v", pm.Calls())
	}
	bad := NewFakeProxmox(Scenario{Fail: map[string]string{StepCreate: "x", StepStart: "x", StepDelete: "x"}})
	_ = bad.CreateContainer(ctx, ContainerSpec{Name: "core"})
	_ = bad.StartContainer(ctx, "core")
	_ = bad.DeleteContainer(ctx, "core")
	if !reflect.DeepEqual(bad.Calls(), want) {
		t.Fatalf("calls %v", bad.Calls())
	}
}

func TestPersistentFakeKeepsNamedContainersAndDeletes(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), FakeHostFile)
	a := NewPersistentFake(Scenario{}, path)
	spec := testContainerSpec()
	if err := a.CreateContainer(ctx, spec); err != nil {
		t.Fatal(err)
	}
	if err := a.StartContainer(ctx, spec.Name); err != nil {
		t.Fatal(err)
	}
	b := NewPersistentFake(Scenario{}, path)
	got, ok, _ := b.GetContainer(ctx, spec.Name)
	if !ok || got.Status != ContainerRunning || !reflect.DeepEqual(got.Spec, spec) {
		t.Fatalf("got %+v %v", got, ok)
	}
	if _, err := b.ExecInLXC(ctx, 100, []string{DatabaseCmd}); err != nil {
		t.Fatalf("db-exec: %v", err)
	}
	if err := b.DeleteContainer(ctx, spec.Name); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := NewPersistentFake(Scenario{}, path).GetContainer(ctx, spec.Name); ok {
		t.Fatal("container hoort weg te zijn")
	}
}

func TestPersistentFakeReadsOldFormatAndMixed(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), FakeHostFile)
	if err := os.WriteFile(path, []byte(`{"100":"running"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	a := NewPersistentFake(Scenario{}, path)
	if st, ok, _ := a.StatusLXC(ctx, 100); !ok || st != "running" {
		t.Fatalf("%q %v", st, ok)
	}
	if err := a.CreateContainer(ctx, testContainerSpec()); err != nil {
		t.Fatal(err)
	}
	b := NewPersistentFake(Scenario{}, path)
	if _, ok, _ := b.StatusLXC(ctx, 100); !ok {
		t.Fatal("VMID 100 verdwenen")
	}
	if _, ok, _ := b.GetContainer(ctx, "fosyx-core"); !ok {
		t.Fatal("container op naam verdwenen")
	}
	if err := b.CreateLXC(ctx, LXCSpec{VMID: 101}); err != nil {
		t.Fatal(err)
	}
}
