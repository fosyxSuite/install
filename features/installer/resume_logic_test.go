package installer

import (
	"errors"
	"reflect"
	"testing"
)

func TestRunState(t *testing.T) {
	for _, tc := range []struct {
		name string
		res  RunResult
		want string
	}{
		{"gelukt", RunResult{}, "done"},
		{"mislukt", RunResult{Err: errors.New("boem")}, "failed"},
		{"onderbroken", RunResult{Interrupted: true}, "interrupted"},
		{"onderbroken voor mislukt", RunResult{Interrupted: true, Err: errors.New("x")}, "interrupted"},
	} {
		if got := RunState(tc.res); got != tc.want {
			t.Errorf("%s: %q, wil %q", tc.name, got, tc.want)
		}
	}
}

func TestAllAlreadyDone(t *testing.T) {
	mk := func(statuses ...string) RunResult {
		var r RunResult
		for _, s := range statuses {
			r.Steps = append(r.Steps, StepResult{Status: s})
		}
		return r
	}
	if AllAlreadyDone(RunResult{}) {
		t.Error("geen stappen is niet 'al klaar'")
	}
	if !AllAlreadyDone(mk(StatusAlreadyDone, StatusAlreadyDone)) {
		t.Error("alles overgeslagen hoort true te zijn")
	}
	if AllAlreadyDone(mk(StatusAlreadyDone, StatusDone)) {
		t.Error("een uitgevoerde stap hoort false te geven")
	}
}

func TestRestartRecords(t *testing.T) {
	steps := []Step{{Name: "a"}, {Name: "b"}, {Name: "c"}}
	priors := []Prior{
		{Name: "c", Done: true},
		{Name: "b", Done: false, Created: Created{VMID: 7, Made: true}},
		{Name: "a", Done: true, Created: Created{VMID: 7, Made: true}},
		{Name: "zonder-stap", Created: Created{Made: true}},
	}
	got := RestartRecords(steps, priors)
	var names []string
	for _, r := range got {
		names = append(names, r.Step.Name)
	}
	if !reflect.DeepEqual(names, []string{"a", "b"}) {
		t.Fatalf("namen = %v", names)
	}
	if got[0].Created != (Created{VMID: 7, Made: true}) {
		t.Fatalf("created = %#v", got[0].Created)
	}
	if len(RestartRecords(steps, nil)) != 0 {
		t.Error("zonder priors niets opruimen")
	}
}
