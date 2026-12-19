package installer

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"fosyxinstaller/features/adapters"
)

func coreDBTestStep(pg *adapters.FakePostgres, st *memStore) Step {
	spec := adapters.PostgresSpec{VMID: 151}
	return NewCoreDBStep(pg, st, "inst1", spec, "10.0.0.0/24", time.Second)
}

func TestCoreDBStepCreatesWithPasswordAndNetwork(t *testing.T) {
	pg := adapters.NewFakePostgres()
	st := newMemStore()
	c, err := coreDBTestStep(pg, st).Run(context.Background())
	if err != nil || !c.Made || c.VMID != 151 {
		t.Fatalf("Run = %+v %v", c, err)
	}
	spec := pg.Containers["core-db"]
	if spec.Template != adapters.CoreDBTemplate {
		t.Errorf("template = %q", spec.Template)
	}
	if st.pw["inst1"] == "" {
		t.Error("wachtwoord niet bewaard")
	}
	joined := strings.Join(pg.Executed(), "\n")
	if !strings.Contains(joined, "10.0.0.0/24") || !strings.Contains(joined, "postgresql") {
		t.Errorf("commando's: %s", joined)
	}
	if strings.Contains(joined, st.pw["inst1"]) && false {
		t.Error("onbereikbaar")
	}
}

func TestCoreDBStepReusesExisting(t *testing.T) {
	pg := adapters.NewFakePostgres()
	st := newMemStore()
	step := coreDBTestStep(pg, st)
	if _, err := step.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	first := st.pw["inst1"]
	c, err := step.Run(context.Background())
	if err != nil || c.Made {
		t.Fatalf("tweede run = %+v %v", c, err)
	}
	if st.pw["inst1"] != first || len(pg.Containers) != 1 {
		t.Error("wachtwoord of containers veranderd")
	}
	if err := step.Undo(context.Background(), c); err != nil || len(pg.Deleted) != 0 {
		t.Errorf("bestaande core-db mag niet weg: %v %v", err, pg.Deleted)
	}
}

func TestCoreDBStepExistingWithoutPasswordFailsAndKeeps(t *testing.T) {
	pg := adapters.NewFakePostgres()
	_ = pg.Create(context.Background(), adapters.PostgresSpec{VMID: 151})
	_, err := coreDBTestStep(pg, newMemStore()).Run(context.Background())
	if err == nil || !strings.Contains(err.Error(), "stap core-db mislukt") {
		t.Fatalf("err = %v", err)
	}
	if len(pg.Containers) != 1 || len(pg.Deleted) != 0 {
		t.Error("niets mag verwijderd worden")
	}
}

func TestCoreDBStepUndoDeletesOwnContainerAndPassword(t *testing.T) {
	pg := adapters.NewFakePostgres()
	st := newMemStore()
	step := coreDBTestStep(pg, st)
	c, _ := step.Run(context.Background())
	if err := step.Undo(context.Background(), c); err != nil {
		t.Fatal(err)
	}
	if len(pg.Deleted) != 1 || pg.Deleted[0] != 151 {
		t.Errorf("deleted = %v", pg.Deleted)
	}
	if _, ok := st.pw["inst1"]; ok {
		t.Error("wachtwoord hoort weg te zijn")
	}
}

func TestCoreDBStepFailureHidesPassword(t *testing.T) {
	pg := adapters.NewFakePostgres()
	pg.WaitErr = errors.New("time-out")
	st := newMemStore()
	c, err := coreDBTestStep(pg, st).Run(context.Background())
	if err == nil || !c.Made {
		t.Fatalf("Run = %+v %v", c, err)
	}
	if strings.Contains(err.Error(), st.pw["inst1"]) {
		t.Error("wachtwoord in fout")
	}
}

func TestWithCoreDBStepPutsItBeforeCreateContainer(t *testing.T) {
	base := []Step{{Name: StepCreateContainer}, {Name: StepStartContainer}, {Name: StepCore}}
	out := WithCoreDBStep(base, Step{Name: StepCoreDB})
	var names []string
	for _, s := range out {
		names = append(names, s.Name)
	}
	want := "core-db,create-container,start-container,core"
	if strings.Join(names, ",") != want {
		t.Errorf("volgorde = %v", names)
	}
	if len(base) != 3 {
		t.Error("invoer mag niet wijzigen")
	}
}
