package installer

import (
	"context"
	"errors"
	"strings"
	"testing"

	"fosyxinstaller/features/adapters"
)

func TestScenarioFreshHostHasExactlyOneRunningContainer(t *testing.T) {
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
}

func TestScenarioSecondRunMakesNoCalls(t *testing.T) {
	ctx := context.Background()
	fake := adapters.NewFakeProxmox(adapters.Scenario{})
	step := NewContainerStep(fake, cspec())
	if _, err := step.Run(ctx); err != nil {
		t.Fatal(err)
	}
	before := fake.Calls()
	c, err := step.Run(ctx)
	if err != nil || c.Made {
		t.Fatalf("tweede run = %+v %v", c, err)
	}
	if len(fake.Calls()) != len(before) {
		t.Errorf("extra aanroepen: %v", fake.Calls())
	}
}

func TestScenarioStoppedContainerReusedWithoutCreate(t *testing.T) {
	ctx := context.Background()
	fake := adapters.NewFakeProxmox(adapters.Scenario{})
	if err := fake.CreateContainer(ctx, cspec()); err != nil {
		t.Fatal(err)
	}
	before := len(fake.Calls())
	c, err := NewContainerStep(fake, cspec()).Run(ctx)
	if err != nil || c.Made {
		t.Fatalf("Run = %+v %v", c, err)
	}
	for _, call := range fake.Calls()[before:] {
		if strings.HasPrefix(call, "create") {
			t.Errorf("onverwachte aanmaak: %s", call)
		}
	}
	info, _, _ := fake.GetContainer(ctx, "core")
	if info.Status != adapters.ContainerRunning {
		t.Errorf("status = %s", info.Status)
	}
}

func TestScenarioStorageMismatchNamesField(t *testing.T) {
	ctx := context.Background()
	fake := adapters.NewFakeProxmox(adapters.Scenario{})
	other := cspec()
	other.Storage = "local"
	if err := fake.CreateContainer(ctx, other); err != nil {
		t.Fatal(err)
	}
	before := len(fake.Calls())
	_, err := NewContainerStep(fake, cspec()).Run(ctx)
	if !errors.Is(err, ErrContainerMismatch) {
		t.Fatalf("err = %v", err)
	}
	for _, want := range []string{"core", "opslag: local ≠ local-lvm"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("fout %q mist %q", err, want)
		}
	}
	info, _, _ := fake.GetContainer(ctx, "core")
	if info.Spec.Storage != "local" || info.Status != adapters.ContainerStopped || len(fake.Calls()) != before {
		t.Errorf("toestand gewijzigd: %+v", info)
	}
}

func TestScenarioMismatchOnMemoryCoresAndDisk(t *testing.T) {
	for field, mod := range map[string]func(*adapters.ContainerSpec){
		"geheugen": func(s *adapters.ContainerSpec) { s.MemoryMB = 512 },
		"cores":    func(s *adapters.ContainerSpec) { s.Cores = 8 },
		"schijf":   func(s *adapters.ContainerSpec) { s.DiskGB = 64 },
	} {
		ctx := context.Background()
		fake := adapters.NewFakeProxmox(adapters.Scenario{})
		other := cspec()
		mod(&other)
		if err := fake.CreateContainer(ctx, other); err != nil {
			t.Fatal(err)
		}
		_, err := NewContainerStep(fake, cspec()).Run(ctx)
		if !errors.Is(err, ErrContainerMismatch) || !strings.Contains(err.Error(), field) {
			t.Errorf("%s: err = %v", field, err)
		}
	}
}

func TestScenarioStartFailureHasCauseNextStepAndNoContainer(t *testing.T) {
	ctx := context.Background()
	fake := adapters.NewFakeProxmox(adapters.Scenario{Fail: map[string]string{adapters.StepStart: "start geweigerd"}})
	_, err := NewContainerStep(fake, cspec()).Run(ctx)
	if err == nil || !strings.Contains(err.Error(), "start geweigerd") ||
		!strings.Contains(err.Error(), "; volgende stap: database") {
		t.Fatalf("err = %v", err)
	}
	if _, ok, _ := fake.GetContainer(ctx, "core"); ok {
		t.Error("container hoort verwijderd te zijn")
	}
}

func TestScenarioRollbackAfterReuseKeepsContainer(t *testing.T) {
	ctx := context.Background()
	fake := adapters.NewFakeProxmox(adapters.Scenario{})
	if err := fake.CreateContainer(ctx, cspec()); err != nil {
		t.Fatal(err)
	}
	step := NewContainerStep(fake, cspec())
	c, err := step.Run(ctx)
	if err != nil || c.Made {
		t.Fatalf("Run = %+v %v", c, err)
	}
	before := len(fake.Calls())
	if err := step.Undo(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := fake.GetContainer(ctx, "core"); !ok || len(fake.Calls()) != before {
		t.Error("container moet blijven staan zonder aanroepen")
	}
}

func TestScenarioRollbackTwiceChangesNothingMore(t *testing.T) {
	ctx := context.Background()
	fake := adapters.NewFakeProxmox(adapters.Scenario{})
	step := NewContainerStep(fake, cspec())
	c, _ := step.Run(ctx)
	if err := step.Undo(ctx, c); err != nil {
		t.Fatal(err)
	}
	after := len(fake.Calls())
	if err := step.Undo(ctx, c); err != nil {
		t.Fatalf("tweede undo: %v", err)
	}
	if _, ok, _ := fake.GetContainer(ctx, "core"); ok {
		t.Error("container hoort weg te zijn")
	}
	if len(fake.Calls()) != after {
		t.Errorf("tweede undo veranderde de nephost: %v", fake.Calls())
	}
}
