package installer

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"fosyxinstaller/features/adapters"
)

func failingDatabase() Step {
	return Step{Name: StepDatabase, Run: func(ctx context.Context) (Created, error) {
		return Created{}, errors.New("database stuk")
	}}
}

func okDatabase() Step {
	return Step{Name: StepDatabase, Run: func(ctx context.Context) (Created, error) {
		return Created{}, nil
	}}
}

func namedSteps(api ContainerStopAPI, db Step) []Step {
	base := []Step{{Name: StepCreateContainer}, {Name: StepStartContainer}, db}
	return WithContainerSteps(base, api, cspec())
}

func statusByName(res RunResult) map[string]string {
	m := map[string]string{}
	for _, s := range res.Steps {
		m[s.Name] = s.Status
	}
	return m
}

func TestWithContainerStepsSuccessCreatesAndRunsContainer(t *testing.T) {
	ctx := context.Background()
	fake := adapters.NewFakeProxmox(adapters.Scenario{})
	res := Execute(ctx, namedSteps(fake, okDatabase()))
	if res.Err != nil {
		t.Fatal(res.Err)
	}
	st := statusByName(res)
	if st[StepCreateContainer] != StatusDone || st[StepStartContainer] != StatusDone || len(res.Steps) != 3 {
		t.Errorf("stappen = %+v", res.Steps)
	}
	info, ok, _ := fake.GetContainer(ctx, "core")
	if !ok || info.Status != adapters.ContainerRunning {
		t.Errorf("container = %+v %v", info, ok)
	}
}

func TestWithContainerStepsDatabaseFailureRollsBackBothSteps(t *testing.T) {
	ctx := context.Background()
	fake := adapters.NewFakeProxmox(adapters.Scenario{})
	res := Execute(ctx, namedSteps(fake, failingDatabase()))
	st := statusByName(res)
	if st[StepCreateContainer] != StatusRolledBack || st[StepStartContainer] != StatusRolledBack || st[StepDatabase] != StatusFailed {
		t.Fatalf("stappen = %+v", res.Steps)
	}
	if _, ok, _ := fake.GetContainer(ctx, "core"); ok {
		t.Error("container hoort verwijderd te zijn")
	}
	calls := fake.Calls()
	stop, del := slices.Index(calls, "stop-container core"), slices.Index(calls, "delete-container core")
	if stop < 0 || del < 0 || stop > del {
		t.Errorf("eerst stoppen, dan verwijderen: %v", calls)
	}
}

func TestWithContainerStepsReusedStoppedContainerIsStoppedAgainOnRollback(t *testing.T) {
	ctx := context.Background()
	fake := adapters.NewFakeProxmox(adapters.Scenario{})
	if err := fake.CreateContainer(ctx, cspec()); err != nil {
		t.Fatal(err)
	}
	res := Execute(ctx, namedSteps(fake, failingDatabase()))
	st := statusByName(res)
	if st[StepCreateContainer] != StatusDone || st[StepStartContainer] != StatusRolledBack {
		t.Fatalf("stappen = %+v", res.Steps)
	}
	info, ok, _ := fake.GetContainer(ctx, "core")
	if !ok || info.Status != adapters.ContainerStopped {
		t.Errorf("de gestopte container hoort te blijven staan, gestopt: %+v %v", info, ok)
	}
}

func TestWithContainerStepsRunningContainerIsLeftAloneOnRollback(t *testing.T) {
	ctx := context.Background()
	fake := adapters.NewFakeProxmox(adapters.Scenario{})
	_ = fake.CreateContainer(ctx, cspec())
	_ = fake.StartContainer(ctx, "core")
	res := Execute(ctx, namedSteps(fake, failingDatabase()))
	if res.RolledBack {
		t.Errorf("niets om terug te draaien: %+v", res.Steps)
	}
	info, _, _ := fake.GetContainer(ctx, "core")
	if info.Status != adapters.ContainerRunning || slices.Contains(fake.Calls(), "stop-container core") {
		t.Errorf("container %+v, calls %v", info, fake.Calls())
	}
}

func TestWithContainerStepsStartFailureLeavesNoHalfContainer(t *testing.T) {
	ctx := context.Background()
	fake := adapters.NewFakeProxmox(adapters.Scenario{Fail: map[string]string{adapters.StepStart: "start stuk"}})
	res := Execute(ctx, namedSteps(fake, okDatabase()))
	if res.Err == nil || res.FailedStep != StepCreateContainer {
		t.Fatalf("res = %+v", res)
	}
	for _, want := range []string{"start stuk", "volgende stap: database"} {
		if !strings.Contains(res.Err.Error(), want) {
			t.Errorf("mist %q in %v", want, res.Err)
		}
	}
	if _, ok, _ := fake.GetContainer(ctx, "core"); ok {
		t.Error("er mag geen halve container blijven staan")
	}
}

func TestWithContainerStepsMismatchChangesNothing(t *testing.T) {
	ctx := context.Background()
	fake := adapters.NewFakeProxmox(adapters.Scenario{})
	other := cspec()
	other.Storage = "data"
	_ = fake.CreateContainer(ctx, other)
	res := Execute(ctx, namedSteps(fake, okDatabase()))
	if res.Err == nil || !strings.Contains(res.Err.Error(), "opslag: data ≠ local-lvm") {
		t.Fatalf("res.Err = %v", res.Err)
	}
	info, _, _ := fake.GetContainer(ctx, "core")
	if info.Status != adapters.ContainerStopped || info.Spec.Storage != "data" {
		t.Errorf("container is gewijzigd: %+v", info)
	}
}

func TestWithContainerStepsKeepsUnknownLayoutUnchanged(t *testing.T) {
	fake := adapters.NewFakeProxmox(adapters.Scenario{})
	base := []Step{{Name: StepDatabase}}
	got := WithContainerSteps(base, fake, cspec())
	if len(got) != 1 || got[0].Name != StepDatabase {
		t.Errorf("got = %+v", got)
	}
}

func TestStartContainerStepUndoOnlyStopsWhatThisRunStarted(t *testing.T) {
	ctx := context.Background()
	fake := adapters.NewFakeProxmox(adapters.Scenario{})
	_ = fake.CreateContainer(ctx, cspec())
	_ = fake.StartContainer(ctx, "core")
	if err := undoStartContainer(ctx, fake, "core", Created{Made: false}); err != nil {
		t.Fatal(err)
	}
	if info, _, _ := fake.GetContainer(ctx, "core"); info.Status != adapters.ContainerRunning {
		t.Error("niet Made: niet stoppen")
	}
	if err := undoStartContainer(ctx, fake, "core", Created{Made: true}); err != nil {
		t.Fatal(err)
	}
	if info, _, _ := fake.GetContainer(ctx, "core"); info.Status != adapters.ContainerStopped {
		t.Error("Made: stoppen")
	}
	if err := undoStartContainer(ctx, fake, "weg", Created{Made: true}); err != nil {
		t.Errorf("onbekende container is geen fout: %v", err)
	}
}
