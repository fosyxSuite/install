package adapters

import (
	"context"
	"errors"
	"sort"
	"strings"
	"testing"
)

func TestRollbackFailsScenarioAndAliasAreValid(t *testing.T) {
	for _, ref := range []string{"terugdraaien-faalt", "rollback-faalt"} {
		sc, err := LoadScenarioRef(ref)
		if err != nil {
			t.Fatalf("%s: %v", ref, err)
		}
		if !sc.RollbackOnFailure || sc.Fail[StepDatabase] == "" || sc.Fail[StepDelete] == "" {
			t.Errorf("%s: scenario = %+v", ref, sc)
		}
		if sc.Name != "terugdraaien-faalt" {
			t.Errorf("%s: naam = %q", ref, sc.Name)
		}
	}
}

func TestRollbackFailsScenarioFailsDatabaseAndDelete(t *testing.T) {
	sc, _ := LoadScenarioRef("terugdraaien-faalt")
	f := NewFakeProxmox(sc)
	ctx := context.Background()
	if err := f.CreateLXC(ctx, LXCSpec{VMID: 100}); err != nil {
		t.Fatal(err)
	}
	if err := f.StartLXC(ctx, 100); err != nil {
		t.Fatal(err)
	}
	if _, err := f.ExecInLXC(ctx, 100, []string{DatabaseCmd}); !errors.Is(err, ErrStepFailed) {
		t.Errorf("database: %v", err)
	}
	if err := f.StopLXC(ctx, 100); err != nil {
		t.Errorf("stoppen hoort te lukken: %v", err)
	}
	if err := f.DeleteLXC(ctx, 100); !errors.Is(err, ErrStepFailed) {
		t.Errorf("verwijderen hoort te falen: %v", err)
	}
	if _, ok := f.State(100); !ok {
		t.Error("container hoort te blijven staan")
	}
}

func TestDatabaseScenarioRollsBackSuccessfully(t *testing.T) {
	sc, err := LoadScenarioRef("database-faalt")
	if err != nil || !sc.RollbackOnFailure || sc.Fail[StepDatabase] == "" || sc.Fail[StepDelete] != "" {
		t.Errorf("database-faalt = %+v, %v", sc, err)
	}
}

func TestHealthScenarioIsBuiltinAndRollsBack(t *testing.T) {
	sc, err := LoadScenarioRef("health-faalt")
	if err != nil || !sc.RollbackOnFailure || sc.Name != "health-faalt" || len(sc.Fail) != 0 {
		t.Errorf("health-faalt = %+v, %v", sc, err)
	}
}

func TestScenarioNamesAreSortedAndListed(t *testing.T) {
	names := ScenarioNames()
	if !sort.StringsAreSorted(names) {
		t.Errorf("niet gesorteerd: %v", names)
	}
	joined := strings.Join(names, ",")
	for _, want := range []string{"versie-te-oud", "rechten-ontbreken", "verbinding-mislukt", "database-faalt", "terugdraaien-faalt", "rollback-faalt", "health-faalt"} {
		if !strings.Contains(joined, want) {
			t.Errorf("%q ontbreekt in %v", want, names)
		}
	}
}

func TestInvalidScenarioMessageListsRollbackScenarios(t *testing.T) {
	_, err := LoadScenarioRef("bestaat-niet")
	if !errors.Is(err, ErrScenarioInvalid) || ExitCode(err) != 2 {
		t.Fatalf("fout %v, code %d", err, ExitCode(err))
	}
	for _, want := range []string{"terugdraaien-faalt", "rollback-faalt", "health-faalt"} {
		if !strings.Contains(err.Error(), want) || !strings.Contains(FriendlyError(err), want) {
			t.Errorf("%q ontbreekt in %q", want, FriendlyError(err))
		}
	}
}

func TestParseScenarioAcceptsRollbackOnFailure(t *testing.T) {
	sc, err := ParseScenario([]byte(`{"rollback_on_failure":true,"fail":{"delete":"nee"}}`))
	if err != nil || !sc.RollbackOnFailure {
		t.Errorf("scenario %+v, fout %v", sc, err)
	}
}
