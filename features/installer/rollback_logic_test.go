package installer

import (
	"reflect"
	"testing"
)

func TestApplyRollbackMergesStatusAndKeepsFailure(t *testing.T) {
	res := RunResult{
		FailedStep: StepDatabase,
		Steps: []StepResult{
			{Name: StepCreateContainer, Status: StatusDone},
			{Name: StepStartContainer, Status: StatusAlreadyDone},
			{Name: StepDatabase, Status: StatusFailed, Error: "stap database: kapot"},
		},
	}
	undone := []StepResult{
		{Name: StepStartContainer, Status: StatusRolledBack},
		{Name: StepCreateContainer, Status: StatusRollbackFailed, RollbackError: "geweigerd"},
	}
	got := ApplyRollback(res, undone)
	want := []StepResult{
		{Name: StepCreateContainer, Status: StatusRollbackFailed, RollbackError: "geweigerd"},
		{Name: StepStartContainer, Status: StatusRolledBack},
		{Name: StepDatabase, Status: StatusFailed, Error: "stap database: kapot"},
	}
	if !reflect.DeepEqual(got.Steps, want) || !got.RolledBack || got.FailedStep != StepDatabase {
		t.Errorf("resultaat = %+v", got)
	}
	if res.Steps[0].Status != StatusDone || res.RolledBack {
		t.Errorf("invoer is veranderd: %+v", res)
	}
}

func TestApplyRollbackWithNothingUndoneChangesNothing(t *testing.T) {
	res := RunResult{Steps: []StepResult{{Name: "a", Status: StatusDone}}}
	got := ApplyRollback(res, nil)
	if got.RolledBack || !reflect.DeepEqual(got.Steps, res.Steps) {
		t.Errorf("resultaat = %+v", got)
	}
}

func TestClearRolledBackResetsOnlySuccessfullyUndoneSteps(t *testing.T) {
	priors := []Prior{
		{Name: StepCreateContainer, Done: true, Created: Created{VMID: 100, Made: true}},
		{Name: StepStartContainer, Done: true, Created: Created{VMID: 100, Made: true}},
		{Name: StepDatabase},
	}
	undone := []StepResult{
		{Name: StepStartContainer, Status: StatusRolledBack},
		{Name: StepCreateContainer, Status: StatusRollbackFailed, RollbackError: "geweigerd"},
	}
	got := ClearRolledBack(priors, undone)
	want := []Prior{
		{Name: StepCreateContainer, Done: true, Created: Created{VMID: 100, Made: true}},
		{Name: StepStartContainer},
		{Name: StepDatabase},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("priors = %+v", got)
	}
	if !priors[1].Done {
		t.Error("invoer is veranderd")
	}
}
