package installer

import (
	"context"
	"testing"
	"time"
)

func TestResumeRecordsStartFinishAndCallsOnStart(t *testing.T) {
	s := &stepSet{made: map[string]bool{}}
	clock := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	now := func() time.Time { clock = clock.Add(time.Second); return clock }
	var running []string
	var startTimes []time.Time
	opts := Options{Now: now, OnStart: func(p []Prior) {
		for _, x := range p {
			if x.Running {
				running = append(running, x.Name)
				startTimes = append(startTimes, x.Started)
			}
		}
	}}
	_, priors := Resume(context.Background(), s.steps(), opts)
	eqStrings(t, "running", running, []string{"a", "b", "c"})
	for _, p := range priors {
		if p.Running || p.Started.IsZero() || !p.Finished.After(p.Started) {
			t.Errorf("prior %+v", p)
		}
	}
	if !startTimes[0].Equal(priors[0].Started) {
		t.Errorf("OnStart zag %v, prior %v", startTimes[0], priors[0].Started)
	}
}

func TestResumeKeepsTimesOfSkippedStepsAndLeavesZeroWithoutNow(t *testing.T) {
	s := &stepSet{made: map[string]bool{}}
	t0 := time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)
	prior := priorsDone("a", "b", "c")
	prior[0].Started, prior[0].Finished = t0, t0.Add(time.Minute)
	_, priors := Resume(context.Background(), s.steps(), Options{Prior: prior})
	if !priors[0].Started.Equal(t0) || !priors[0].Finished.Equal(t0.Add(time.Minute)) {
		t.Errorf("overgeslagen stap verloor zijn tijden: %+v", priors[0])
	}
	_, fresh := Resume(context.Background(), s.steps(), Options{})
	if !fresh[0].Started.IsZero() || !fresh[0].Finished.IsZero() {
		t.Errorf("zonder Now moeten tijden leeg blijven: %+v", fresh[0])
	}
}
