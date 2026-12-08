package hostkeys

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"fosyxinstaller/platform"
)

func newRepo(t *testing.T) (*Repository, *sql.DB) {
	t.Helper()
	db, err := platform.OpenDB("sqlite::memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := platform.Migrate(db); err != nil {
		t.Fatal(err)
	}
	now := func() time.Time { return time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC) }
	return NewRepository(db, now), db
}

func TestGetWithoutKey(t *testing.T) {
	repo, _ := newRepo(t)
	fp, ok, err := repo.Get(context.Background(), "pve1")
	if err != nil || ok || fp != "" {
		t.Errorf("Get = %q, %v, %v", fp, ok, err)
	}
}

func TestSaveAndGetPerHost(t *testing.T) {
	repo, _ := newRepo(t)
	ctx := context.Background()
	if err := repo.Save(ctx, "pve1", "SHA256:a"); err != nil {
		t.Fatal(err)
	}
	if err := repo.Save(ctx, "pve2", "SHA256:b"); err != nil {
		t.Fatal(err)
	}
	fp, ok, err := repo.Get(ctx, "pve1")
	if err != nil || !ok || fp != "SHA256:a" {
		t.Errorf("pve1 = %q, %v, %v", fp, ok, err)
	}
}

func TestSaveReplacesWithoutSecondRow(t *testing.T) {
	repo, db := newRepo(t)
	ctx := context.Background()
	_ = repo.Save(ctx, "pve1", "SHA256:a")
	if err := repo.Save(ctx, "pve1", "SHA256:b"); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM host_keys`).Scan(&n); err != nil || n != 1 {
		t.Errorf("rijen = %d, %v", n, err)
	}
	if fp, _, _ := repo.Get(ctx, "pve1"); fp != "SHA256:b" {
		t.Errorf("fp = %q", fp)
	}
}
