package state

import (
	"context"
	"testing"
	"time"
)

func TestSaveAndLatestKeepStepTimesAndRunning(t *testing.T) {
	repo := newTestRepo(t)
	t0 := time.Date(2026, 12, 8, 10, 0, 5, 0, time.UTC)
	run := InstallRun{Host: "pve.lan", State: "running", Steps: []StepRow{
		{Name: "a", Status: "done", Done: true, Started: t0, Finished: t0.Add(time.Second)},
		{Name: "b", Status: "running", Started: t0.Add(2 * time.Second)},
		{Name: "c"},
	}}
	if _, err := repo.Save(context.Background(), run); err != nil {
		t.Fatal(err)
	}
	got, found, err := repo.Latest(context.Background())
	if err != nil || !found || len(got.Steps) != 3 {
		t.Fatalf("found %v, err %v, %+v", found, err, got)
	}
	a, b, c := got.Steps[0], got.Steps[1], got.Steps[2]
	if !a.Started.Equal(t0) || !a.Finished.Equal(t0.Add(time.Second)) {
		t.Errorf("a: %+v", a)
	}
	if StepStatus(b) != StatusRunning || !b.Started.Equal(t0.Add(2*time.Second)) || !b.Finished.IsZero() {
		t.Errorf("b: %+v", b)
	}
	if !c.Started.IsZero() || !c.Finished.IsZero() {
		t.Errorf("c: %+v", c)
	}
}
