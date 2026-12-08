package installer

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"fosyxinstaller/features/adapters"
)

var testSpec = adapters.LXCSpec{VMID: 100, Hostname: "core"}

func fakeFor(t *testing.T, scenario string) *adapters.FakeProxmox {
	t.Helper()
	sc, err := adapters.LoadScenarioRef(scenario)
	if err != nil {
		t.Fatal(err)
	}
	return adapters.NewFakeProxmox(sc)
}

func statuses(r RunResult) []string {
	out := []string{}
	for _, s := range r.Steps {
		out = append(out, s.Name+":"+s.Status)
	}
	return out
}

func TestDatabaseFailureRollsBackInReverseOrder(t *testing.T) {
	fake := fakeFor(t, "database-faalt")
	res := Execute(context.Background(), NewInstallSteps(fake, testSpec))

	wantCalls := []string{"create 100", "start 100", "exec 100", "stop 100", "delete 100"}
	if got := fake.Calls(); !reflect.DeepEqual(got, wantCalls) {
		t.Fatalf("calls = %v, want %v", got, wantCalls)
	}
	if _, ok := fake.State(100); ok {
		t.Fatal("container hoort verwijderd te zijn")
	}
	want := []string{"create-container:rolled_back", "start-container:rolled_back", "database:failed"}
	if got := statuses(res); !reflect.DeepEqual(got, want) {
		t.Fatalf("statuses = %v", got)
	}
	if res.FailedStep != StepDatabase || !res.RolledBack || res.Err == nil {
		t.Fatalf("result = %#v", res)
	}
}

func TestSuccessfulRunKeepsEverything(t *testing.T) {
	fake := fakeFor(t, "")
	res := Execute(context.Background(), NewInstallSteps(fake, testSpec))
	if res.Err != nil || res.RolledBack || res.FailedStep != "" {
		t.Fatalf("result = %#v", res)
	}
	if st, _ := fake.State(100); st != "running" {
		t.Fatalf("state = %q", st)
	}
	want := []string{"create 100", "start 100", "exec 100"}
	if got := fake.Calls(); !reflect.DeepEqual(got, want) {
		t.Fatalf("calls = %v", got)
	}
}

func TestExistingContainerIsNeverTouched(t *testing.T) {
	// Zelfde vmid: create faalt, er mag niets gestopt of verwijderd worden.
	fake := fakeFor(t, "")
	fake.AddExisting(100, "running")
	res := Execute(context.Background(), NewInstallSteps(fake, testSpec))
	if res.Err == nil || res.FailedStep != StepCreateContainer {
		t.Fatalf("result = %#v", res)
	}
	if got := fake.Calls(); !reflect.DeepEqual(got, []string{"create 100"}) {
		t.Fatalf("calls = %v", got)
	}
	if st, ok := fake.State(100); !ok || st != "running" {
		t.Fatalf("bestaande container is aangeraakt: %q %v", st, ok)
	}
	want := []string{"create-container:failed", "start-container:skipped", "database:skipped"}
	if got := statuses(res); !reflect.DeepEqual(got, want) {
		t.Fatalf("statuses = %v", got)
	}
}

func TestOtherExistingContainerSurvivesRollback(t *testing.T) {
	fake := fakeFor(t, "database-faalt")
	fake.AddExisting(200, "running")
	Execute(context.Background(), NewInstallSteps(fake, testSpec))
	if st, ok := fake.State(200); !ok || st != "running" {
		t.Fatalf("container 200 is aangeraakt: %q %v", st, ok)
	}
	for _, c := range fake.Calls() {
		if c == "stop 200" || c == "delete 200" {
			t.Fatalf("onverwachte aanroep %s", c)
		}
	}
}

// logSteps maakt stappen die hun Undo-volgorde in log zetten.
func logSteps(log *[]string, boom error, undoErr map[string]error) []Step {
	mk := func(name string, made bool, runErr error) Step {
		return Step{
			Name: name,
			Run:  func(ctx context.Context) (Created, error) { return Created{Made: made}, runErr },
			Undo: func(ctx context.Context, c Created) error {
				*log = append(*log, "undo "+name)
				return undoErr[name]
			},
		}
	}
	return []Step{mk("a", true, nil), mk("b", true, nil), mk("c", true, boom), mk("d", true, nil)}
}

func TestFailedStepIsCleanedUpWhenItCreatedSomething(t *testing.T) {
	var log []string
	boom := errors.New("boem")
	res := Execute(context.Background(), logSteps(&log, boom, nil))
	if want := []string{"undo c", "undo b", "undo a"}; !reflect.DeepEqual(log, want) {
		t.Fatalf("undo-volgorde = %v", log)
	}
	if !errors.Is(res.Err, boom) {
		t.Fatalf("Err = %v", res.Err)
	}
	if res.Steps[2].Error != "boem" || res.Steps[3].Status != StatusSkipped {
		t.Fatalf("steps = %#v", res.Steps)
	}
}

func TestFailedStepWithoutCreationIsNotUndone(t *testing.T) {
	var log []string
	steps := logSteps(&log, errors.New("boem"), nil)
	steps[2].Run = func(ctx context.Context) (Created, error) { return Created{}, errors.New("boem") }
	Execute(context.Background(), steps)
	if want := []string{"undo b", "undo a"}; !reflect.DeepEqual(log, want) {
		t.Fatalf("undo-volgorde = %v", log)
	}
}

func TestUndoFailureDoesNotStopRollback(t *testing.T) {
	var log []string
	undoErr := map[string]error{"b": errors.New("undo b stuk")}
	res := Execute(context.Background(), logSteps(&log, errors.New("boem"), undoErr))
	if want := []string{"undo c", "undo b", "undo a"}; !reflect.DeepEqual(log, want) {
		t.Fatalf("undo-volgorde = %v", log)
	}
	if res.Steps[1].Status != StatusRollbackFailed || res.Steps[1].RollbackError != "undo b stuk" {
		t.Fatalf("stap b = %#v", res.Steps[1])
	}
	if res.Steps[0].Status != StatusRolledBack || res.Steps[0].RollbackError != "" {
		t.Fatalf("stap a = %#v", res.Steps[0])
	}
}

func TestRollbackWorksAfterCancellation(t *testing.T) {
	var log []string
	ctx, cancel := context.WithCancel(context.Background())
	steps := logSteps(&log, nil, nil)
	steps[1].Run = func(context.Context) (Created, error) {
		cancel()
		return Created{}, errors.New("geannuleerd")
	}
	steps[0].Undo = func(c context.Context, _ Created) error {
		if c.Err() != nil {
			return c.Err()
		}
		log = append(log, "undo a")
		return nil
	}
	Execute(ctx, steps)
	if !reflect.DeepEqual(log, []string{"undo a"}) {
		t.Fatalf("log = %v", log)
	}
}
