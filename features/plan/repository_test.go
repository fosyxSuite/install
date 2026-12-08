package plan

import (
	"context"
	"testing"
	"time"

	"fosyxinstaller/platform"
)

func newRepo(t *testing.T) *Repository {
	t.Helper()
	db, err := platform.OpenDB("sqlite:" + t.TempDir() + "/t.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := platform.Migrate(db); err != nil {
		t.Fatal(err)
	}
	return NewRepository(db, func() time.Time { return time.Unix(0, 0) })
}

func TestLoadWithoutPlan(t *testing.T) {
	if _, ok, err := newRepo(t).Load(context.Background()); ok || err != nil {
		t.Errorf("ok=%v err=%v", ok, err)
	}
}

func TestSaveReplacesTheSingleActivePlan(t *testing.T) {
	r := newRepo(t)
	ctx := context.Background()
	a := Keuzes{Host: "a", DHCP: true, Naam: "n1"}
	b := Keuzes{Host: "b", IP: "10.0.0.5/24", Gateway: "10.0.0.1", Naam: "n2"}
	for _, k := range []Keuzes{a, b} {
		if err := r.Save(ctx, k); err != nil {
			t.Fatal(err)
		}
	}
	got, ok, err := r.Load(ctx)
	if err != nil || !ok || got != b {
		t.Errorf("got %+v ok=%v err=%v", got, ok, err)
	}
	var n int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM plan").Scan(&n); err != nil || n != 1 {
		t.Errorf("rijen = %d (%v)", n, err)
	}
}
