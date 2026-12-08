package installer

import (
	"context"
	"errors"
	"strings"
	"testing"

	"fosyxinstaller/features/adapters"
)

func cspec() adapters.ContainerSpec {
	return adapters.ContainerSpec{Name: "core", Storage: "local-lvm", Bridge: "vmbr0", DHCP: true,
		MemoryMB: 2048, Cores: 2, DiskGB: 16, Template: "local:vztmpl/debian-12.tar.zst"}
}

func TestContainerStepCreatesAndStartsOnEmptyHost(t *testing.T) {
	ctx := context.Background()
	fake := adapters.NewFakeProxmox(adapters.Scenario{})
	c, err := NewContainerStep(fake, cspec()).Run(ctx)
	if err != nil || !c.Made {
		t.Fatalf("Run = %+v %v", c, err)
	}
	info, ok, _ := fake.GetContainer(ctx, "core")
	if !ok || info.Status != adapters.ContainerRunning {
		t.Fatalf("container = %+v %v", info, ok)
	}
}

func TestContainerStepSecondRunReusesContainer(t *testing.T) {
	ctx := context.Background()
	fake := adapters.NewFakeProxmox(adapters.Scenario{})
	step := NewContainerStep(fake, cspec())
	if _, err := step.Run(ctx); err != nil {
		t.Fatal(err)
	}
	before := len(fake.Calls())
	c, err := step.Run(ctx)
	if err != nil || c.Made {
		t.Fatalf("tweede run = %+v %v", c, err)
	}
	if len(fake.Calls()) != before {
		t.Errorf("er mocht niets worden aangemaakt: %v", fake.Calls())
	}
}

func TestContainerStepDifferentSettingsFailsWithoutChange(t *testing.T) {
	ctx := context.Background()
	fake := adapters.NewFakeProxmox(adapters.Scenario{})
	other := cspec()
	other.Bridge = "vmbr1"
	if err := fake.CreateContainer(ctx, other); err != nil {
		t.Fatal(err)
	}
	_, err := NewContainerStep(fake, cspec()).Run(ctx)
	if !errors.Is(err, ErrContainerMismatch) || !strings.Contains(err.Error(), "core") {
		t.Fatalf("err = %v", err)
	}
	info, _, _ := fake.GetContainer(ctx, "core")
	if info.Spec.Bridge != "vmbr1" || info.Status != adapters.ContainerStopped {
		t.Errorf("container is gewijzigd: %+v", info)
	}
}

func TestContainerStepAdapterFailureNamesCauseAndNextStep(t *testing.T) {
	fake := adapters.NewFakeProxmox(adapters.InsufficientStorageScenario())
	_, err := NewContainerStep(fake, cspec()).Run(context.Background())
	if err == nil {
		t.Fatal("fout verwacht")
	}
	for _, want := range []string{"onvoldoende opslagruimte", StepCreateContainer, StepDatabase} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("fout %q mist %q", err, want)
		}
	}
}

func TestContainerStepRollbackOnlyRemovesOwnContainer(t *testing.T) {
	ctx := context.Background()
	fake := adapters.NewFakeProxmox(adapters.Scenario{})
	step := NewContainerStep(fake, cspec())
	c, _ := step.Run(ctx)
	if err := step.Undo(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := fake.GetContainer(ctx, "core"); ok {
		t.Error("eigen container hoort weg te zijn")
	}

	if _, err := step.Run(ctx); err != nil {
		t.Fatal(err)
	}
	c2, _ := step.Run(ctx) // bestaat al: Made=false
	if err := step.Undo(ctx, c2); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := fake.GetContainer(ctx, "core"); !ok {
		t.Error("bestaande container moet blijven staan")
	}
}

func TestSameContainerSettings(t *testing.T) {
	a, b := cspec(), cspec()
	b.Template = "anders"
	if !sameContainerSettings(a, b) {
		t.Error("sjabloon telt niet mee")
	}
	for _, mod := range []func(*adapters.ContainerSpec){
		func(s *adapters.ContainerSpec) { s.Storage = "x" },
		func(s *adapters.ContainerSpec) { s.DHCP = false; s.IP = "10.0.0.2/24"; s.Gateway = "10.0.0.1" },
		func(s *adapters.ContainerSpec) { s.MemoryMB = 1 },
		func(s *adapters.ContainerSpec) { s.Cores = 9 },
		func(s *adapters.ContainerSpec) { s.DiskGB = 1 },
	} {
		c := cspec()
		mod(&c)
		if sameContainerSettings(a, c) {
			t.Errorf("verschil niet herkend: %+v", c)
		}
	}
}

func TestContainerStepErrorKeepsCause(t *testing.T) {
	cause := errors.New("kapot")
	err := containerStepError(cause)
	if !errors.Is(err, cause) || !strings.Contains(err.Error(), StepDatabase) {
		t.Errorf("err = %v", err)
	}
	if containerStepError(nil) != nil {
		t.Error("nil blijft nil")
	}
}
