package installer

import (
	"context"
	"strings"
	"testing"

	"fosyxinstaller/features/adapters"
)

func TestContainerStepStoppedContainerIsStartedNotRecreated(t *testing.T) {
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
}

func TestContainerStepStartFailureRemovesNewContainer(t *testing.T) {
	ctx := context.Background()
	fake := adapters.NewFakeProxmox(adapters.Scenario{Fail: map[string]string{adapters.StepStart: "start geweigerd"}})
	_, err := NewContainerStep(fake, cspec()).Run(ctx)
	if err == nil {
		t.Fatal("fout verwacht")
	}
	for _, want := range []string{"start geweigerd", StepDatabase} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("fout %q mist %q", err, want)
		}
	}
	if _, ok, _ := fake.GetContainer(ctx, "core"); ok {
		t.Error("net aangemaakte container hoort verwijderd te zijn")
	}
}

func TestContainerStepCreateFailureLeavesNothing(t *testing.T) {
	ctx := context.Background()
	fake := adapters.NewFakeProxmox(adapters.InsufficientStorageScenario())
	_, _ = NewContainerStep(fake, cspec()).Run(ctx)
	if _, ok, _ := fake.GetContainer(ctx, "core"); ok {
		t.Error("geen half aangemaakte container verwacht")
	}
}

func TestContainerStepRollbackTwiceIsNoError(t *testing.T) {
	ctx := context.Background()
	fake := adapters.NewFakeProxmox(adapters.Scenario{})
	step := NewContainerStep(fake, cspec())
	c, _ := step.Run(ctx)
	for i := 0; i < 2; i++ {
		if err := step.Undo(ctx, c); err != nil {
			t.Fatalf("undo %d: %v", i+1, err)
		}
	}
}
