package installer

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"fosyxinstaller/features/adapters"
)

// stepSet bouwt stappen a, b en c die hun aanroepen loggen.
type stepSet struct {
	log      []string
	fail     map[string]error
	made     map[string]bool
	checks   map[string]bool // aanwezig = de stap heeft een Check met deze uitkomst
	checkErr map[string]error
}

func (s *stepSet) steps() []Step {
	var out []Step
	for _, name := range []string{"a", "b", "c"} {
		name := name
		st := Step{
			Name: name,
			Run: func(ctx context.Context) (Created, error) {
				s.log = append(s.log, "run "+name)
				return Created{VMID: 100, Made: s.made[name]}, s.fail[name]
			},
			Undo: func(ctx context.Context, c Created) error {
				s.log = append(s.log, "undo "+name)
				return nil
			},
		}
		if ok, has := s.checks[name]; has {
			st.Check = func(ctx context.Context) (bool, error) {
				s.log = append(s.log, "check "+name)
				return ok, s.checkErr[name]
			}
		}
		out = append(out, st)
	}
	return out
}

func priorsDone(names ...string) []Prior {
	out := []Prior{}
	for _, n := range names {
		out = append(out, Prior{Name: n, Done: true, Created: Created{VMID: 100, Made: true}})
	}
	return out
}

func eqStrings(t *testing.T, what string, got, want []string) {
	t.Helper()
	if len(got) == 0 && len(want) == 0 {
		return
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%s = %v, want %v", what, got, want)
	}
}

func TestResumeFreshRunsEverything(t *testing.T) {
	s := &stepSet{made: map[string]bool{"a": true}}
	res, priors := Resume(context.Background(), s.steps(), Options{})
	if res.Err != nil || res.FailedStep != "" || res.RolledBack || res.Interrupted {
		t.Fatalf("res = %#v", res)
	}
	eqStrings(t, "statuses", statuses(res), []string{"a:done", "b:done", "c:done"})
	eqStrings(t, "log", s.log, []string{"run a", "run b", "run c"})
	want := []Prior{
		{Name: "a", Done: true, Created: Created{VMID: 100, Made: true}},
		{Name: "b", Done: true, Created: Created{VMID: 100}},
		{Name: "c", Done: true, Created: Created{VMID: 100}},
	}
	if !reflect.DeepEqual(priors, want) {
		t.Fatalf("priors = %#v", priors)
	}
}

func TestResumeSkipsFinishedStepsAndRunsTheRest(t *testing.T) {
	s := &stepSet{}
	res, priors := Resume(context.Background(), s.steps(), Options{Prior: priorsDone("a", "b")})
	if res.Err != nil {
		t.Fatalf("Err = %v", res.Err)
	}
	eqStrings(t, "statuses", statuses(res), []string{"a:already_done", "b:already_done", "c:done"})
	eqStrings(t, "log", s.log, []string{"run c"})
	if priors[0].Created != (Created{VMID: 100, Made: true}) || !priors[1].Done || !priors[2].Done {
		t.Fatalf("priors = %#v", priors)
	}
}

func TestResumeFailureKeepsEarlierSteps(t *testing.T) {
	boom := errors.New("boem")
	s := &stepSet{fail: map[string]error{"c": boom}, made: map[string]bool{"a": true, "b": true}}
	res, priors := Resume(context.Background(), s.steps(), Options{})
	eqStrings(t, "statuses", statuses(res), []string{"a:done", "b:done", "c:failed"})
	eqStrings(t, "log", s.log, []string{"run a", "run b", "run c"})
	if !errors.Is(res.Err, boom) || res.FailedStep != "c" || res.RolledBack || res.Interrupted {
		t.Fatalf("res = %#v", res)
	}
	if res.Steps[2].Error != "boem" {
		t.Fatalf("Error = %q", res.Steps[2].Error)
	}
	if !priors[0].Done || !priors[1].Done || priors[2].Done {
		t.Fatalf("priors = %#v", priors)
	}
}

func TestResumeUndoesOnlyTheFailedStepItself(t *testing.T) {
	s := &stepSet{fail: map[string]error{"c": errors.New("boem")}, made: map[string]bool{"a": true, "b": true, "c": true}}
	res, priors := Resume(context.Background(), s.steps(), Options{})
	eqStrings(t, "log", s.log, []string{"run a", "run b", "run c", "undo c"})
	eqStrings(t, "statuses", statuses(res), []string{"a:done", "b:done", "c:rolled_back"})
	if res.FailedStep != "c" || !res.RolledBack {
		t.Fatalf("res = %#v", res)
	}
	if priors[2] != (Prior{Name: "c"}) || !priors[1].Done || !priors[1].Created.Made {
		t.Fatalf("priors = %#v", priors)
	}
}

func TestResumeRerunsEverythingAfterAFailedCheck(t *testing.T) {
	s := &stepSet{checks: map[string]bool{"b": false}}
	res, _ := Resume(context.Background(), s.steps(), Options{Prior: priorsDone("a", "b", "c")})
	eqStrings(t, "statuses", statuses(res), []string{"a:already_done", "b:done", "c:done"})
	eqStrings(t, "log", s.log, []string{"check b", "run b", "run c"})
}

func TestResumeTrustsOnlyStepsItDidItself(t *testing.T) {
	// b heeft een Check die "true" zegt, maar er is geen Prior voor b: niet overnemen.
	s := &stepSet{checks: map[string]bool{"a": true, "b": true}}
	res, _ := Resume(context.Background(), s.steps(), Options{Prior: priorsDone("a")})
	eqStrings(t, "statuses", statuses(res), []string{"a:already_done", "b:done", "c:done"})
	eqStrings(t, "log", s.log, []string{"check a", "run b", "run c"})
}

func TestResumeCheckErrorFailsTheStepAndKeepsPriors(t *testing.T) {
	s := &stepSet{
		checks:   map[string]bool{"b": false},
		checkErr: map[string]error{"b": errors.New("host onbereikbaar")},
	}
	res, priors := Resume(context.Background(), s.steps(), Options{Prior: priorsDone("a", "b", "c")})
	eqStrings(t, "statuses", statuses(res), []string{"a:already_done", "b:failed", "c:skipped"})
	eqStrings(t, "log", s.log, []string{"check b"})
	if res.FailedStep != "b" || res.Err == nil || res.Steps[1].Error != "host onbereikbaar" {
		t.Fatalf("res = %#v", res)
	}
	if !reflect.DeepEqual(priors, priorsDone("a", "b", "c")) {
		t.Fatalf("priors moeten ongewijzigd blijven: %#v", priors)
	}
}

func TestResumeFailureInvalidatesLaterPriors(t *testing.T) {
	s := &stepSet{checks: map[string]bool{"a": false}, fail: map[string]error{"a": errors.New("boem")}}
	res, priors := Resume(context.Background(), s.steps(), Options{Prior: priorsDone("a", "b", "c")})
	eqStrings(t, "statuses", statuses(res), []string{"a:failed", "b:skipped", "c:skipped"})
	want := []Prior{
		{Name: "a"},
		{Name: "b", Created: Created{VMID: 100, Made: true}},
		{Name: "c", Created: Created{VMID: 100, Made: true}},
	}
	if !reflect.DeepEqual(priors, want) {
		t.Fatalf("priors = %#v", priors)
	}
}

func TestResumeCancelledBeforeStartChangesNothing(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s := &stepSet{}
	called := 0
	res, priors := Resume(ctx, s.steps(), Options{Prior: priorsDone("a"), OnStep: func([]Prior) { called++ }})
	if !res.Interrupted || !errors.Is(res.Err, context.Canceled) || res.FailedStep != "" {
		t.Fatalf("res = %#v", res)
	}
	eqStrings(t, "statuses", statuses(res), []string{"a:skipped", "b:skipped", "c:skipped"})
	eqStrings(t, "log", s.log, nil)
	if called != 0 {
		t.Fatalf("OnStep %d keer aangeroepen", called)
	}
	want := append(priorsDone("a"), Prior{Name: "b"}, Prior{Name: "c"})
	if !reflect.DeepEqual(priors, want) {
		t.Fatalf("priors = %#v", priors)
	}
}

func TestResumeCancelledBetweenStepsKeepsFinishedWork(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	s := &stepSet{}
	steps := s.steps()
	steps[0].Run = func(context.Context) (Created, error) {
		s.log = append(s.log, "run a")
		cancel()
		return Created{VMID: 100}, nil
	}
	res, priors := Resume(ctx, steps, Options{})
	eqStrings(t, "statuses", statuses(res), []string{"a:done", "b:skipped", "c:skipped"})
	if !res.Interrupted || !errors.Is(res.Err, context.Canceled) || res.FailedStep != "" {
		t.Fatalf("res = %#v", res)
	}
	if !priors[0].Done || priors[1].Done {
		t.Fatalf("priors = %#v", priors)
	}
}

func TestResumeCancelledDuringAStepIsInterrupted(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	s := &stepSet{}
	steps := s.steps()
	steps[1].Run = func(c context.Context) (Created, error) {
		cancel()
		return Created{}, c.Err()
	}
	res, priors := Resume(ctx, steps, Options{})
	eqStrings(t, "statuses", statuses(res), []string{"a:done", "b:failed", "c:skipped"})
	if !res.Interrupted || !errors.Is(res.Err, context.Canceled) || res.FailedStep != "b" {
		t.Fatalf("res = %#v", res)
	}
	if !priors[0].Done || priors[1].Done {
		t.Fatalf("priors = %#v", priors)
	}
}

func TestResumeReportsProgressAfterEveryStepWithCopies(t *testing.T) {
	s := &stepSet{fail: map[string]error{"c": errors.New("boem")}}
	var calls [][]Prior
	Resume(context.Background(), s.steps(), Options{OnStep: func(p []Prior) { calls = append(calls, p) }})
	if len(calls) != 3 {
		t.Fatalf("OnStep %d keer aangeroepen, wil 3", len(calls))
	}
	if !calls[0][0].Done || calls[0][1].Done {
		t.Fatalf("na stap a = %#v (kopie niet bewaard?)", calls[0])
	}
	if !calls[1][1].Done || calls[2][2].Done {
		t.Fatalf("na b / c = %#v / %#v", calls[1], calls[2])
	}
}

func persistentFake(t *testing.T, scenario, path string) *adapters.PersistentFake {
	t.Helper()
	sc, err := adapters.LoadScenarioRef(scenario)
	if err != nil {
		t.Fatal(err)
	}
	return adapters.NewPersistentFake(sc, path)
}

func TestResumeContinuesAtTheFailedDatabaseStep(t *testing.T) {
	path := filepath.Join(t.TempDir(), adapters.FakeHostFile)
	res, priors := Resume(context.Background(), NewInstallSteps(persistentFake(t, "database-faalt", path), testSpec), Options{})
	eqStrings(t, "run 1", statuses(res), []string{"create-container:done", "start-container:done", "database:failed"})
	if res.RolledBack {
		t.Fatal("voltooide stappen horen te blijven staan")
	}

	second := persistentFake(t, "", path)
	res, _ = Resume(context.Background(), NewInstallSteps(second, testSpec), Options{Prior: priors})
	eqStrings(t, "run 2", statuses(res), []string{"create-container:already_done", "start-container:already_done", "database:done"})
	if res.Err != nil {
		t.Fatalf("Err = %v", res.Err)
	}
	eqStrings(t, "calls", second.Calls(), []string{"exec 100"})
}

func TestResumeRecreatesAContainerThatWasRemoved(t *testing.T) {
	path := filepath.Join(t.TempDir(), adapters.FakeHostFile)
	_, priors := Resume(context.Background(), NewInstallSteps(persistentFake(t, "", path), testSpec), Options{})
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	second := persistentFake(t, "", path)
	res, _ := Resume(context.Background(), NewInstallSteps(second, testSpec), Options{Prior: priors})
	eqStrings(t, "statuses", statuses(res), []string{"create-container:done", "start-container:done", "database:done"})
	eqStrings(t, "calls", second.Calls(), []string{"create 100", "start 100", "exec 100"})
}

func TestResumeRestartsAStoppedContainer(t *testing.T) {
	path := filepath.Join(t.TempDir(), adapters.FakeHostFile)
	_, priors := Resume(context.Background(), NewInstallSteps(persistentFake(t, "", path), testSpec), Options{})
	if err := persistentFake(t, "", path).StopLXC(context.Background(), 100); err != nil {
		t.Fatal(err)
	}
	third := persistentFake(t, "", path)
	res, _ := Resume(context.Background(), NewInstallSteps(third, testSpec), Options{Prior: priors})
	eqStrings(t, "statuses", statuses(res), []string{"create-container:already_done", "start-container:done", "database:done"})
	eqStrings(t, "calls", third.Calls(), []string{"start 100", "exec 100"})
}

func TestUndoPreviousRemovesWhatWasMadeInReverseOrder(t *testing.T) {
	s := &stepSet{}
	priors := []Prior{
		{Name: "a", Done: true, Created: Created{VMID: 100, Made: true}},
		{Name: "b", Done: true, Created: Created{VMID: 100, Made: true}},
		{Name: "c", Done: true},
	}
	got := UndoPrevious(context.Background(), s.steps(), priors)
	eqStrings(t, "log", s.log, []string{"undo b", "undo a"})
	if len(got) != 2 || got[0].Status != StatusRolledBack || got[0].Name != "b" {
		t.Fatalf("got = %#v", got)
	}
}
