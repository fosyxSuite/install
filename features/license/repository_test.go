package license

import (
	"context"
	"encoding/hex"
	"errors"
	"testing"
	"time"

	"fosyxinstaller/platform"
)

func newRepo(t *testing.T) *Repository {
	t.Helper()
	db, err := platform.OpenDB("sqlite::memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := platform.Migrate(db); err != nil {
		t.Fatal(err)
	}
	return NewRepository(db)
}

func TestSaveLoadReplaceAndActive(t *testing.T) {
	ctx := context.Background()
	r := newRepo(t)
	pub, priv := keys(t)
	hexPub := hex.EncodeToString(pub)
	now := time.Date(2029, 1, 1, 0, 0, 0, 0, time.UTC)
	if _, err := r.Load(ctx); !errors.Is(err, ErrNoLicense) {
		t.Fatalf("leeg: %v", err)
	}
	if _, err := Active(ctx, r, hexPub, now); !errors.Is(err, ErrNoLicense) {
		t.Fatalf("active leeg: %v", err)
	}
	old := Sign(priv, License{Customer: "Oud", Expires: "2020-01-01", MaxNodes: 2})
	good := Sign(priv, License{Customer: "Acme", Expires: "2030-01-01", MaxNodes: 4})
	if err := r.Save(ctx, old); err != nil {
		t.Fatal(err)
	}
	if _, err := Active(ctx, r, hexPub, now); !errors.Is(err, ErrExpired) {
		t.Errorf("verlopen opgeslagen sleutel: %v", err)
	}
	if err := r.Save(ctx, good); err != nil {
		t.Fatal(err)
	}
	l, err := Active(ctx, r, hexPub, now)
	if err != nil || l.Customer != "Acme" || l.MaxNodes != 4 {
		t.Errorf("active = %+v, %v", l, err)
	}
	if _, err := Active(ctx, r, "", now); !errors.Is(err, ErrNoPublicKey) {
		t.Errorf("zonder publieke sleutel: %v", err)
	}
}
