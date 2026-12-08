package installer

import (
	"reflect"
	"testing"
)

func TestReverseRecords(t *testing.T) {
	a, b, c := Record{Created: Created{VMID: 1}}, Record{Created: Created{VMID: 2}}, Record{Created: Created{VMID: 3}}
	in := []Record{a, b, c}
	got := ReverseRecords(in)
	ids := []int{got[0].Created.VMID, got[1].Created.VMID, got[2].Created.VMID}
	if !reflect.DeepEqual(ids, []int{3, 2, 1}) {
		t.Fatalf("volgorde = %v", ids)
	}
	if in[0].Created.VMID != 1 {
		t.Fatal("invoer is gewijzigd")
	}
	if got := ReverseRecords(nil); got == nil || len(got) != 0 {
		t.Fatalf("nil moet lege slice geven: %#v", got)
	}
}

func TestNeedsUndoOnlyForWhatThisRunMade(t *testing.T) {
	if NeedsUndo(Created{VMID: 100}) {
		t.Fatal("niet zelf gemaakt: niets opruimen")
	}
	if !NeedsUndo(Created{VMID: 100, Made: true}) {
		t.Fatal("zelf gemaakt: opruimen")
	}
}

func TestBuildResult(t *testing.T) {
	names := []string{"a", "b", "c", "d"}
	forward := []StepResult{
		{Name: "a", Status: StatusDone},
		{Name: "b", Status: StatusDone},
		{Name: "c", Status: StatusFailed, Error: "stuk"},
	}
	rollback := []StepResult{
		{Name: "c", Status: StatusRolledBack},
		{Name: "b", Status: StatusRollbackFailed, RollbackError: "undo stuk"},
		{Name: "a", Status: StatusRolledBack},
	}
	got := BuildResult(names, forward, rollback)
	want := []StepResult{
		{Name: "a", Status: StatusRolledBack},
		{Name: "b", Status: StatusRollbackFailed, RollbackError: "undo stuk"},
		{Name: "c", Status: StatusRolledBack, Error: "stuk"},
		{Name: "d", Status: StatusSkipped},
	}
	if !reflect.DeepEqual(got.Steps, want) {
		t.Fatalf("steps = %#v", got.Steps)
	}
	if got.FailedStep != "c" || !got.RolledBack || got.Err != nil {
		t.Fatalf("result = %#v", got)
	}
}

func TestBuildResultSuccess(t *testing.T) {
	got := BuildResult([]string{"a"}, []StepResult{{Name: "a", Status: StatusDone}}, nil)
	if got.FailedStep != "" || got.RolledBack || got.Steps[0].Status != StatusDone {
		t.Fatalf("result = %#v", got)
	}
}
