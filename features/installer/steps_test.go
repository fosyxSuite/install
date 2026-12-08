package installer

import (
	"context"
	"reflect"
	"testing"

	"fosyxinstaller/features/adapters"
)

func TestStepChecksAndIdempotentUndo(t *testing.T) {
	ctx := context.Background()
	fake := adapters.NewFakeProxmox(adapters.Scenario{})
	steps := NewInstallSteps(fake, testSpec)
	create, start := steps[0], steps[1]

	if ok, err := create.Check(ctx); err != nil || ok {
		t.Fatalf("create-check zonder container = %v %v", ok, err)
	}
	if err := create.Undo(ctx, Created{VMID: 100, Made: true}); err != nil || len(fake.Calls()) != 0 {
		t.Fatalf("undo zonder container: %v, calls %v", err, fake.Calls())
	}

	fake.AddExisting(100, "stopped")
	if ok, _ := create.Check(ctx); !ok {
		t.Error("create-check: container bestaat")
	}
	if ok, _ := start.Check(ctx); ok {
		t.Error("start-check: gestopte container draait niet")
	}
	if err := start.Undo(ctx, Created{VMID: 100, Made: true}); err != nil || len(fake.Calls()) != 0 {
		t.Fatalf("undo van gestopte container: %v, calls %v", err, fake.Calls())
	}

	fake.AddExisting(100, "running")
	if ok, _ := start.Check(ctx); !ok {
		t.Error("start-check: container draait")
	}
	if err := start.Undo(ctx, Created{VMID: 100, Made: true}); err != nil {
		t.Fatal(err)
	}
	if err := create.Undo(ctx, Created{VMID: 100, Made: true}); err != nil {
		t.Fatal(err)
	}
	if want := []string{"stop 100", "delete 100"}; !reflect.DeepEqual(fake.Calls(), want) {
		t.Fatalf("calls = %v, wil %v", fake.Calls(), want)
	}
	if _, ok := fake.State(100); ok {
		t.Error("container hoort weg te zijn")
	}
	if steps[2].Check != nil {
		t.Error("de databasestap heeft geen stap-controle")
	}
}
