package adapters

import (
	"context"
	"reflect"
	"testing"
)

func TestDatabaseScenarioFailsOnlyTheDatabaseCommand(t *testing.T) {
	sc, err := LoadScenarioRef("database-faalt")
	if err != nil {
		t.Fatal(err)
	}
	f := NewFakeProxmox(sc)
	ctx := context.Background()
	if err := f.CreateLXC(ctx, LXCSpec{VMID: 100}); err != nil {
		t.Fatal(err)
	}
	if err := f.StartLXC(ctx, 100); err != nil {
		t.Fatal(err)
	}
	if _, err := f.ExecInLXC(ctx, 100, []string{"echo", "hi"}); err != nil {
		t.Fatalf("gewoon commando moet lukken: %v", err)
	}
	if _, err := f.ExecInLXC(ctx, 100, []string{DatabaseCmd}); err == nil {
		t.Fatal("databasecommando moet falen in scenario database-faalt")
	}
}

func TestFakeRecordsCallsAndExistingContainers(t *testing.T) {
	f := NewFakeProxmox(Scenario{})
	f.AddExisting(200, "running")
	ctx := context.Background()
	_ = f.CreateLXC(ctx, LXCSpec{VMID: 100})
	_ = f.StartLXC(ctx, 100)
	_ = f.StopLXC(ctx, 100)
	_ = f.DeleteLXC(ctx, 100)
	want := []string{"create 100", "start 100", "stop 100", "delete 100"}
	if got := f.Calls(); !reflect.DeepEqual(got, want) {
		t.Fatalf("calls = %v, want %v", got, want)
	}
	if st, ok := f.State(200); !ok || st != "running" {
		t.Fatalf("bestaande container: %q %v", st, ok)
	}
	if _, ok := f.State(100); ok {
		t.Fatal("container 100 hoort weg te zijn")
	}
}
