package installer

import (
	"context"
	"errors"
	"strings"
	"testing"

	"fosyxinstaller/features/adapters"
)

func coreFlowSteps(pg *adapters.FakePostgres, st *memStore, coreErr error) []Step {
	ok := func(context.Context) (Created, error) { return Created{Made: true}, nil }
	base := []Step{
		{Name: StepCreateContainer, Run: ok},
		{Name: StepStartContainer, Run: ok},
		{Name: StepCore, Run: func(context.Context) (Created, error) { return Created{}, coreErr }},
	}
	return WithCoreDBStep(base, coreDBTestStep(pg, st))
}

func stepNames(res RunResult) string {
	var n []string
	for _, s := range res.Steps {
		n = append(n, s.Name)
	}
	return strings.Join(n, ",")
}

func TestCoreDBFlowOrderTemplateAndPostgres16(t *testing.T) {
	pg := adapters.NewFakePostgres()
	st := newMemStore()
	res := Execute(context.Background(), coreFlowSteps(pg, st, nil))
	if res.Err != nil {
		t.Fatal(res.Err)
	}
	if got := stepNames(res); got != "core-db,create-container,start-container,core" {
		t.Errorf("volgorde = %s", got)
	}
	if !strings.Contains(pg.Containers["core-db"].Template, "debian-13") {
		t.Errorf("template = %q", pg.Containers["core-db"].Template)
	}
	joined := strings.Join(pg.Executed(), "\n")
	for _, want := range []string{"postgresql-16", "10.0.0.0/24", "CREATE DATABASE fosyx OWNER fosyx", "host fosyx fosyx 10.0.0.0/24"} {
		if !strings.Contains(joined, want) {
			t.Errorf("commando's missen %q", want)
		}
	}
	if strings.Count(joined, "scram-sha-256") != 1 {
		t.Error("precies één toegestane bron verwacht")
	}
}

func TestCoreDBFlowCoreFailureRollsBackOwnDB(t *testing.T) {
	pg := adapters.NewFakePostgres()
	st := newMemStore()
	res := Execute(context.Background(), coreFlowSteps(pg, st, errors.New("core stuk")))
	if res.Err == nil || !res.RolledBack {
		t.Fatalf("res = %+v", res)
	}
	if len(pg.Deleted) != 1 || pg.Deleted[0] != 151 {
		t.Errorf("deleted = %v", pg.Deleted)
	}
	if _, ok := st.pw["inst1"]; ok {
		t.Error("wachtwoord hoort weg te zijn")
	}
}

func TestCoreDBFlowCoreFailureKeepsPreExistingDB(t *testing.T) {
	pg := adapters.NewFakePostgres()
	st := newMemStore()
	if _, err := coreDBTestStep(pg, st).Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	pw := st.pw["inst1"]
	res := Execute(context.Background(), coreFlowSteps(pg, st, errors.New("core stuk")))
	if res.Err == nil {
		t.Fatal("fout verwacht")
	}
	if len(pg.Deleted) != 0 || len(pg.Containers) != 1 || st.pw["inst1"] != pw {
		t.Errorf("bestaande core-db moet blijven: %v", pg.Deleted)
	}
}

func TestCoreDBFlowErrorNeverContainsPassword(t *testing.T) {
	pg := adapters.NewFakePostgres()
	st := newMemStore()
	res := Execute(context.Background(), coreFlowSteps(pg, st, errors.New("core stuk")))
	pw := st.pw["inst1"]
	if pw != "" && strings.Contains(res.Err.Error(), pw) {
		t.Error("wachtwoord in fout")
	}
}
