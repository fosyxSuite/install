package state

import (
	"context"
	"reflect"
	"testing"

	"fosyxinstaller/platform"
)

func newTestRepo(t *testing.T) *Repository {
	t.Helper()
	db, err := platform.OpenDB(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := platform.Migrate(db); err != nil {
		t.Fatal(err)
	}
	return NewRepository(db)
}

func sampleRun() InstallRun {
	return InstallRun{
		Host: "pve.lan", VMID: 100, Adapter: "fake", Config: `{"host":"pve.lan"}`, State: "failed",
		Steps: []StepRow{
			{Name: "create-container", Status: "done", Done: true, Made: true, VMID: 100},
			{Name: "start-container", Status: "done", Done: true, Made: true, VMID: 100},
			{Name: "database", Status: "failed", Error: "database kon niet worden ingericht"},
		},
	}
}

func TestLatestWithoutInstallations(t *testing.T) {
	repo := newTestRepo(t)
	if _, found, err := repo.Latest(context.Background()); err != nil || found {
		t.Fatalf("found %v, err %v", found, err)
	}
}

func TestSaveAndLatestRoundTrip(t *testing.T) {
	ctx := context.Background()
	repo := newTestRepo(t)
	id, err := repo.Save(ctx, sampleRun())
	if err != nil || id <= 0 {
		t.Fatalf("id %d, err %v", id, err)
	}
	got, found, err := repo.Latest(ctx)
	if err != nil || !found {
		t.Fatalf("found %v, err %v", found, err)
	}
	want := sampleRun()
	want.ID = id
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %#v\nwant %#v", got, want)
	}
}

func TestSaveKeepsExplicitStatusAndDerivesMissingOne(t *testing.T) {
	ctx := context.Background()
	repo := newTestRepo(t)
	run := sampleRun()
	run.Steps = []StepRow{
		{Name: "a", Status: "rolled_back"},
		{Name: "b", Status: "rollback_failed", Made: true},
		{Name: "c", Done: true},
		{Name: "d", Error: "stuk"},
		{Name: "e"},
	}
	if _, err := repo.Save(ctx, run); err != nil {
		t.Fatal(err)
	}
	got, _, _ := repo.Latest(ctx)
	var statuses []string
	for _, s := range got.Steps {
		statuses = append(statuses, s.Status)
	}
	want := []string{"rolled_back", "rollback_failed", "done", "failed", "pending"}
	if !reflect.DeepEqual(statuses, want) {
		t.Fatalf("statussen %v, verwacht %v", statuses, want)
	}
}

func TestSaveWithIDUpdatesInPlaceAndReplacesSteps(t *testing.T) {
	ctx := context.Background()
	repo := newTestRepo(t)
	id, _ := repo.Save(ctx, sampleRun())

	run := sampleRun()
	run.ID, run.State = id, "done"
	run.Steps = []StepRow{{Name: "create-container", Done: true}}
	back, err := repo.Save(ctx, run)
	if err != nil || back != id {
		t.Fatalf("id %d (wil %d), err %v", back, id, err)
	}
	got, _, _ := repo.Latest(ctx)
	if got.State != "done" || len(got.Steps) != 1 || got.Steps[0].Made {
		t.Fatalf("got = %#v", got)
	}
	var count int
	if err := repo.db.QueryRow("SELECT COUNT(*) FROM installaties").Scan(&count); err != nil || count != 1 {
		t.Fatalf("aantal installaties = %d, err %v", count, err)
	}
}

func TestSaveUnknownIDFails(t *testing.T) {
	repo := newTestRepo(t)
	run := sampleRun()
	run.ID = 99
	if _, err := repo.Save(context.Background(), run); err == nil {
		t.Fatal("onbekend id moet een fout geven")
	}
}

func TestLatestIgnoresLegacyRowsAndPicksTheNewest(t *testing.T) {
	ctx := context.Background()
	repo := newTestRepo(t)
	if _, err := repo.db.Exec("INSERT INTO installaties (id, host_id) VALUES (7, 1)"); err != nil {
		t.Fatal(err)
	}
	if _, found, _ := repo.Latest(ctx); found {
		t.Fatal("een oude rij zonder state is geen hervatbare installatie")
	}
	first, _ := repo.Save(ctx, sampleRun())
	second := sampleRun()
	second.Host = "andere.lan"
	secondID, _ := repo.Save(ctx, second)
	if secondID <= first {
		t.Fatalf("ids %d, %d", first, secondID)
	}
	got, _, _ := repo.Latest(ctx)
	if got.ID != secondID || got.Host != "andere.lan" {
		t.Fatalf("got = %#v", got)
	}
}
