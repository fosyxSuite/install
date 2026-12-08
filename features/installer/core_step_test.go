package installer

import (
	"context"
	"errors"
	"strings"
	"testing"

	"fosyxinstaller/features/adapters"
)

type spyCore struct {
	inner *adapters.FakeCore
	calls []string
}

func newSpyCore(t *testing.T, scenario string) *spyCore {
	t.Helper()
	f, err := adapters.NewFakeCore(scenario)
	if err != nil {
		t.Fatal(err)
	}
	return &spyCore{inner: f}
}

func (s *spyCore) StartCore(ctx context.Context, sp adapters.CoreSpec) error {
	s.calls = append(s.calls, "start")
	return s.inner.StartCore(ctx, sp)
}

func (s *spyCore) CreateAdmin(ctx context.Context, u, p string) error {
	s.calls = append(s.calls, "admin")
	return s.inner.CreateAdmin(ctx, u, p)
}

func (s *spyCore) Health(ctx context.Context) error {
	s.calls = append(s.calls, "health")
	return s.inner.Health(ctx)
}

func (s *spyCore) count(name string) int {
	n := 0
	for _, c := range s.calls {
		if c == name {
			n++
		}
	}
	return n
}

const testAdminPW = "Geheim-Wachtwoord-123"

func TestCoreStepDefaultRunsStartAdminHealthInOrder(t *testing.T) {
	core := newSpyCore(t, "")
	c, err := NewCoreStep(core, "core", "admin", testAdminPW, false, nil).Run(context.Background())
	if err != nil || !c.Made {
		t.Fatalf("Run = %+v %v", c, err)
	}
	if got := strings.Join(core.calls, ","); got != "start,admin,health" {
		t.Errorf("volgorde = %s", got)
	}
}

func TestCoreStepHealthFailureReportsAndMarksCreated(t *testing.T) {
	core := newSpyCore(t, adapters.CoreHealthFails)
	step := NewCoreStep(core, "core", "admin", testAdminPW, true, func(string) { t.Error("geen wachtwoord bij falen") })
	c, err := step.Run(context.Background())
	if err == nil || !c.Made {
		t.Fatalf("Run = %+v %v", c, err)
	}
	for _, want := range []string{StepCore, "mislukt"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("fout %q mist %q", err, want)
		}
	}
	if err := step.Undo(context.Background(), c); err != nil {
		t.Errorf("Undo = %v", err)
	}
}

func TestCoreStepStartFailureMakesNothing(t *testing.T) {
	core := newSpyCore(t, adapters.CoreStartFails)
	c, err := NewCoreStep(core, "core", "admin", testAdminPW, false, nil).Run(context.Background())
	if err == nil || c.Made {
		t.Fatalf("Run = %+v %v", c, err)
	}
	if core.count("admin") != 0 {
		t.Error("geen beheerder zonder gestarte Core")
	}
}

func TestCoreStepAdminFailureIsRolledBackToo(t *testing.T) {
	core := newSpyCore(t, adapters.CoreAdminFails)
	c, err := NewCoreStep(core, "core", "admin", testAdminPW, false, nil).Run(context.Background())
	if err == nil || !c.Made {
		t.Fatalf("Run = %+v %v", c, err)
	}
	if core.count("health") != 0 {
		t.Error("geen gezondheidscontrole na mislukte beheerder")
	}
}

func TestCoreStepSecondRunDoesNotStartAgain(t *testing.T) {
	core := newSpyCore(t, "")
	step := NewCoreStep(core, "core", "admin", testAdminPW, false, nil)
	if _, err := step.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	c, err := step.Run(context.Background())
	if err != nil || c.Made {
		t.Fatalf("tweede run = %+v %v", c, err)
	}
	if core.count("start") != 1 || core.count("admin") != 1 {
		t.Errorf("calls = %v", core.calls)
	}
	if ok, _ := step.Check(context.Background()); !ok {
		t.Error("Check hoort true te geven")
	}
}

func TestCoreStepPasswordOnlyPassedWhenGeneratedAndNeverInErrors(t *testing.T) {
	var got string
	core := newSpyCore(t, "")
	if _, err := NewCoreStep(core, "core", "admin", testAdminPW, true, func(p string) { got = p }).Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got != testAdminPW {
		t.Errorf("onPassword kreeg %q", got)
	}
	got = ""
	if _, err := NewCoreStep(newSpyCore(t, ""), "core", "admin", testAdminPW, false, func(p string) { got = p }).Run(context.Background()); err != nil || got != "" {
		t.Errorf("niet gegenereerd: got %q err %v", got, err)
	}
	_, err := NewCoreStep(newSpyCore(t, adapters.CoreAdminFails), "core", "admin", testAdminPW, true, nil).Run(context.Background())
	if err == nil || strings.Contains(err.Error(), testAdminPW) {
		t.Errorf("fout mag wachtwoord niet bevatten: %v", err)
	}
}

func TestCoreStepErrorKeepsCause(t *testing.T) {
	cause := errors.New("kapot")
	err := coreStepError(cause)
	if !errors.Is(err, cause) || !strings.Contains(err.Error(), "core") {
		t.Errorf("err = %v", err)
	}
	if coreStepError(nil) != nil {
		t.Error("nil blijft nil")
	}
}
