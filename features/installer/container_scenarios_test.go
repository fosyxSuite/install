package installer

import (
	"context"
	"errors"
	"strings"
	"testing"

	"fosyxinstaller/features/adapters"
)

// countCalls telt de regels in Calls() die met prefix beginnen.
func countCalls(f *adapters.FakeProxmox, prefix string) int {
	n := 0
	for _, c := range f.Calls() {
		if strings.HasPrefix(c, prefix) {
			n++
		}
	}
	return n
}

func failScenario(step, msg string) adapters.Scenario {
	return adapters.Scenario{Name: "test", Fail: map[string]string{step: msg}}
}

func TestScenarioFreshHostCreatesOneRunningContainer(t *testing.T) {
	ctx := context.Background()
	fake := adapters.NewFakeProxmox(adapters.Scenario{})
	c, err := NewContainerStep(fake, cspec()).Run(ctx)
	if err != nil || !c.Made {
		t.Fatalf("Run = %+v %v", c, err)
	}
	info, ok, _ := fake.GetContainer(ctx, "core")
	if !ok || info.Status != adapters.ContainerRunning || !sameContainerSettings(info.Spec, cspec()) {
		t.Fatalf("container = %+v %v", info, ok)
	}
	if countCalls(fake, "create-container") != 1 {
		t.Errorf("calls = %v", fake.Calls())
	}
}

func TestScenarioSecondRunAddsNoCalls(t *testing.T) {
	ctx := context.Background()
	fake := adapters.NewFakeProxmox(adapters.Scenario{})
	step := NewContainerStep(fake, cspec())
	if _, err := step.Run(ctx); err != nil {
		t.Fatal(err)
	}
	creates, starts := countCalls(fake, "create-container"), countCalls(fake, "start-container")
	c, err := step.Run(ctx)
	if err != nil || c.Made {
		t.Fatalf("tweede run = %+v %v", c, err)
	}
	if countCalls(fake, "create-container") != creates || countCalls(fake, "start-container") != starts {
		t.Errorf("extra aanroepen: %v", fake.Calls())
	}
}

func TestScenarioStoppedContainerIsReusedAndStarted(t *testing.T) {
	ctx := context.Background()
	fake := adapters.NewFakeProxmox(adapters.Scenario{})
	if err := fake.CreateContainer(ctx, cspec()); err != nil {
		t.Fatal(err)
	}
	c, err := NewContainerStep(fake, cspec()).Run(ctx)
	if err != nil || c.Made {
		t.Fatalf("Run = %+v %v", c, err)
	}
	info, _, _ := fake.GetContainer(ctx, "core")
	if info.Status != adapters.ContainerRunning {
		t.Errorf("status = %s", info.Status)
	}
	if countCalls(fake, "create-container") != 1 || countCalls(fake, "start-container") != 1 {
		t.Errorf("calls = %v", fake.Calls())
	}
}

func assertMismatch(t *testing.T, mod func(*adapters.ContainerSpec), want string) {
	t.Helper()
	ctx := context.Background()
	fake := adapters.NewFakeProxmox(adapters.Scenario{})
	existing := cspec()
	mod(&existing)
	if err := fake.CreateContainer(ctx, existing); err != nil {
		t.Fatal(err)
	}
	before := append([]string(nil), fake.Calls()...)
	_, err := NewContainerStep(fake, cspec()).Run(ctx)
	if !errors.Is(err, ErrContainerMismatch) {
		t.Fatalf("err = %v", err)
	}
	for _, w := range []string{"core", want} {
		if !strings.Contains(err.Error(), w) {
			t.Errorf("fout %q mist %q", err, w)
		}
	}
	info, _, _ := fake.GetContainer(ctx, "core")
	if info.Spec != existing || info.Status != adapters.ContainerStopped {
		t.Errorf("container gewijzigd: %+v", info)
	}
	if strings.Join(fake.Calls(), "|") != strings.Join(before, "|") {
		t.Errorf("calls veranderd: %v", fake.Calls())
	}
}

func TestScenarioMismatchStorage(t *testing.T) {
	assertMismatch(t, func(s *adapters.ContainerSpec) { s.Storage = "data" }, "opslag: data ≠ local-lvm")
}

func TestScenarioMismatchBridge(t *testing.T) {
	assertMismatch(t, func(s *adapters.ContainerSpec) { s.Bridge = "vmbr1" }, "bridge: vmbr1 ≠ vmbr0")
}

func TestScenarioMismatchMemory(t *testing.T) {
	assertMismatch(t, func(s *adapters.ContainerSpec) { s.MemoryMB = 512 }, "geheugen: 512 ≠ 2048")
}

func TestScenarioMismatchCores(t *testing.T) {
	assertMismatch(t, func(s *adapters.ContainerSpec) { s.Cores = 8 }, "cores: 8 ≠ 2")
}

func TestScenarioMismatchDisk(t *testing.T) {
	assertMismatch(t, func(s *adapters.ContainerSpec) { s.DiskGB = 4 }, "schijf: 4 ≠ 16")
}

func TestScenarioCreateFailureNamesCauseAndNextStep(t *testing.T) {
	ctx := context.Background()
	fake := adapters.NewFakeProxmox(failScenario(adapters.StepCreate, "schijf kapot"))
	_, err := NewContainerStep(fake, cspec()).Run(ctx)
	if err == nil || !strings.Contains(err.Error(), "schijf kapot") ||
		!strings.Contains(err.Error(), "; volgende stap: database") {
		t.Fatalf("err = %v", err)
	}
	if _, ok, _ := fake.GetContainer(ctx, "core"); ok {
		t.Error("container hoort niet te bestaan")
	}
}

func TestScenarioStartFailureRemovesContainer(t *testing.T) {
	ctx := context.Background()
	fake := adapters.NewFakeProxmox(failScenario(adapters.StepStart, "start stuk"))
	_, err := NewContainerStep(fake, cspec()).Run(ctx)
	if err == nil || !strings.Contains(err.Error(), "start stuk") ||
		!strings.Contains(err.Error(), "; volgende stap: database") {
		t.Fatalf("err = %v", err)
	}
	if _, ok, _ := fake.GetContainer(ctx, "core"); ok {
		t.Error("container hoort verwijderd te zijn")
	}
	want := "create-container core|start-container core|delete-container core"
	if got := strings.Join(fake.Calls(), "|"); got != want {
		t.Errorf("calls = %s", got)
	}
}

func TestScenarioUndoMadeRemovesContainer(t *testing.T) {
	ctx := context.Background()
	fake := adapters.NewFakeProxmox(adapters.Scenario{})
	step := NewContainerStep(fake, cspec())
	c, _ := step.Run(ctx)
	if err := step.Undo(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := fake.GetContainer(ctx, "core"); ok {
		t.Error("container hoort weg te zijn")
	}
}

func TestScenarioUndoNotMadeKeepsContainer(t *testing.T) {
	ctx := context.Background()
	fake := adapters.NewFakeProxmox(adapters.Scenario{})
	step := NewContainerStep(fake, cspec())
	if _, err := step.Run(ctx); err != nil {
		t.Fatal(err)
	}
	if err := step.Undo(ctx, Created{Made: false}); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := fake.GetContainer(ctx, "core"); !ok {
		t.Error("container moet blijven")
	}
	if countCalls(fake, "delete-container") != 0 {
		t.Errorf("calls = %v", fake.Calls())
	}
}

func TestScenarioUndoTwiceIsHarmless(t *testing.T) {
	ctx := context.Background()
	fake := adapters.NewFakeProxmox(adapters.Scenario{})
	step := NewContainerStep(fake, cspec())
	c, _ := step.Run(ctx)
	if err := step.Undo(ctx, c); err != nil {
		t.Fatal(err)
	}
	before := len(fake.Calls())
	if err := step.Undo(ctx, c); err != nil {
		t.Fatalf("tweede undo: %v", err)
	}
	if len(fake.Calls()) != before {
		t.Errorf("extra aanroepen: %v", fake.Calls())
	}
}
