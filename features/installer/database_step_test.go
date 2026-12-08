package installer

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/secrets"
)

type memStore struct {
	pw      map[string]string
	deleted []string
}

func newMemStore() *memStore { return &memStore{pw: map[string]string{}} }

func (m *memStore) SetDBPassword(_ context.Context, id, p string) error {
	m.pw[id] = p
	return nil
}

func (m *memStore) GetDBPassword(_ context.Context, id string) (string, error) {
	p, ok := m.pw[id]
	if !ok {
		return "", secrets.ErrSecretNotFound
	}
	return p, nil
}

func (m *memStore) Delete(_ context.Context, name string) error {
	m.deleted = append(m.deleted, name)
	for id := range m.pw {
		if n, _ := secrets.DBPasswordSecretName(id); n == name {
			delete(m.pw, id)
		}
	}
	return nil
}

func dbStep(t *testing.T, scenario string, st *memStore) Step {
	t.Helper()
	dbm, err := adapters.NewFakeDBM(scenario)
	if err != nil {
		t.Fatal(err)
	}
	return NewDatabaseStep(dbm, st, "inst1", "core", 50*time.Millisecond)
}

func TestDatabaseStepReadySucceedsAndStoresPassword(t *testing.T) {
	st := newMemStore()
	c, err := dbStep(t, "klaar", st).Run(context.Background())
	if err != nil || !c.Made {
		t.Fatalf("Run = %+v %v", c, err)
	}
	if len(st.pw["inst1"]) < secrets.DBPasswordLength {
		t.Errorf("wachtwoord niet bewaard: %q", st.pw["inst1"])
	}
}

func TestDatabaseStepSecondRunCreatesNothing(t *testing.T) {
	st := newMemStore()
	step := dbStep(t, "klaar", st)
	if _, err := step.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	first := st.pw["inst1"]
	c, err := step.Run(context.Background())
	if err != nil || c.Made {
		t.Fatalf("tweede run = %+v %v", c, err)
	}
	if st.pw["inst1"] != first {
		t.Error("wachtwoord mocht niet veranderen")
	}
	if ok, _ := step.Check(context.Background()); !ok {
		t.Error("Check hoort true te geven")
	}
}

func TestDatabaseStepNeverReadyFailsReadablyWithoutPassword(t *testing.T) {
	st := newMemStore()
	step := dbStep(t, "nooit-klaar", st)
	c, err := step.Run(context.Background())
	if err == nil || !c.Made {
		t.Fatalf("Run = %+v %v", c, err)
	}
	pw := st.pw["inst1"]
	if pw == "" || strings.Contains(err.Error(), pw) {
		t.Errorf("fout mag wachtwoord niet bevatten: %v", err)
	}
	for _, want := range []string{StepDatabase, "time-out"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("fout %q mist %q", err, want)
		}
	}
	if err := step.Undo(context.Background(), c); err != nil {
		t.Fatal(err)
	}
	if _, ok := st.pw["inst1"]; ok {
		t.Error("wachtwoord hoort na terugdraaien weg te zijn")
	}
}

func TestDatabaseStepInstallFailureIsRolledBackToo(t *testing.T) {
	st := newMemStore()
	_, err := dbStep(t, "installatie-mislukt", st).Run(context.Background())
	if err == nil || !strings.Contains(err.Error(), "mislukt") {
		t.Fatalf("err = %v", err)
	}
}

func TestDatabaseStepUndoOnlyRemovesOwnPassword(t *testing.T) {
	st := newMemStore()
	step := dbStep(t, "klaar", st)
	if err := step.Undo(context.Background(), Created{Made: false}); err != nil {
		t.Fatal(err)
	}
	if len(st.deleted) != 0 {
		t.Errorf("niets verwijderen: %v", st.deleted)
	}
	if err := step.Undo(context.Background(), Created{Made: true}); err != nil {
		t.Fatal(err)
	}
	if len(st.deleted) != 1 {
		t.Errorf("deleted = %v", st.deleted)
	}
}

func TestDatabaseStepErrorKeepsCause(t *testing.T) {
	cause := errors.New("time-out: te laat")
	err := databaseStepError(cause)
	if !errors.Is(err, cause) || !strings.Contains(err.Error(), "database") {
		t.Errorf("err = %v", err)
	}
	if databaseStepError(nil) != nil {
		t.Error("nil blijft nil")
	}
}
