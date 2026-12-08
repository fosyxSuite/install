package secrets

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"fosyxinstaller/platform"
)

func TestSetPersistsOnlyEncryptedBytes(t *testing.T) {
	ctx := context.Background()
	db, path := openSecretTestDB(t)
	t.Setenv("APP_MASTER_KEY", strings.Repeat("12", masterKeySize))
	service := startService(t)
	store := NewRepository(db, service, nil)
	value := []byte("fixture-token-78d33e2c-3512-4e56-845f-8331f5a40089")

	if err := store.Set(ctx, "api-token", value); err != nil {
		t.Fatal(err)
	}
	var kind string
	var ciphertext []byte
	err := db.QueryRowContext(ctx,
		`SELECT typeof(ciphertext), ciphertext FROM secrets WHERE name = ?`, "api-token",
	).Scan(&kind, &ciphertext)
	if err != nil {
		t.Fatal(err)
	}
	if kind != "blob" {
		t.Fatalf("SQLite-type van ciphertext = %q, verwacht blob", kind)
	}
	got, err := service.Decrypt(ciphertext)
	if err != nil || !bytes.Equal(got, value) {
		t.Fatal("de opgeslagen BLOB bevat geen geldig versleuteld bericht voor deze waarde")
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	onDisk, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(onDisk, ciphertext) {
		t.Fatal("de versleutelde waarde ontbreekt in app.db")
	}
	if bytes.Contains(onDisk, value) {
		t.Fatal("app.db bevat de waarde in klaartekst")
	}
}

func TestListReturnsOnlyNamesAndCreationDates(t *testing.T) {
	ctx := context.Background()
	db, _ := openSecretTestDB(t)
	t.Setenv("APP_MASTER_KEY", strings.Repeat("12", masterKeySize))
	clock := time.Date(2026, 12, 7, 11, 12, 13, 0, time.FixedZone("UTC+1", 3600))
	store := NewRepository(db, startService(t), func() time.Time { return clock })

	empty, err := store.List(ctx)
	if err != nil || empty == nil || len(empty) != 0 {
		t.Fatalf("lege lijst moet een lege slice geven, kreeg lengte %d en fout %v", len(empty), err)
	}
	for _, name := range []string{"zulu", "alpha"} {
		if err := store.Set(ctx, name, []byte("alleen voor deze fixture")); err != nil {
			t.Fatal(err)
		}
	}
	// De metadata moet ook leesbaar zijn als ontsleuteling niet mogelijk is.
	if _, err := db.ExecContext(ctx, `UPDATE secrets SET ciphertext = X'00' WHERE name = ?`, "alpha"); err != nil {
		t.Fatal(err)
	}

	items, err := store.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(items)
	if err != nil {
		t.Fatal(err)
	}
	want := `[{"name":"alpha","created_at":"2026-12-07T10:12:13Z"},{"name":"zulu","created_at":"2026-12-07T10:12:13Z"}]`
	if string(data) != want {
		t.Fatal("List moet alfabetisch uitsluitend naam en UTC-aanmaakdatum teruggeven")
	}
}

func TestSetOverwritesWithoutCreatingAnotherRow(t *testing.T) {
	ctx := context.Background()
	db, _ := openSecretTestDB(t)
	t.Setenv("APP_MASTER_KEY", strings.Repeat("12", masterKeySize))
	created := time.Date(2026, 12, 7, 10, 12, 13, 456, time.UTC)
	now := created
	store := NewRepository(db, startService(t), func() time.Time { return now })

	if err := store.Set(ctx, "token", []byte("eerste fixturewaarde")); err != nil {
		t.Fatal(err)
	}
	now = now.Add(time.Hour)
	replacement := []byte("tweede fixturewaarde")
	if err := store.Set(ctx, "token", replacement); err != nil {
		t.Fatal(err)
	}

	var count int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM secrets WHERE name = ?`, "token").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("verwacht één rij voor dezelfde naam, kreeg %d", count)
	}
	got, err := store.Reveal(ctx, "token")
	if err != nil || !bytes.Equal(got, replacement) {
		t.Fatal("Reveal moet na overschrijven de tweede waarde teruggeven")
	}
	items, err := store.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || !items[0].CreatedAt.Equal(created) {
		t.Fatal("overschrijven moet de oorspronkelijke aanmaakdatum behouden")
	}
}

func TestRevealReturnsOriginalBytesAfterReopening(t *testing.T) {
	ctx := context.Background()
	db, path := openSecretTestDB(t)
	t.Setenv("APP_MASTER_KEY", strings.Repeat("12", masterKeySize))
	store := NewRepository(db, startService(t), nil)
	value := []byte{'s', 0x00, 0xff, '\n'}

	if err := store.Set(ctx, "ssh-key", value); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := platform.OpenDB("sqlite:" + path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if err := platform.Migrate(reopened); err != nil {
		t.Fatal(err)
	}
	store = NewRepository(reopened, startService(t), nil)

	got, err := store.Reveal(ctx, "ssh-key")
	if err != nil || !bytes.Equal(got, value) {
		t.Fatal("Reveal moet na heropenen de oorspronkelijke bytes teruggeven")
	}
	got, err = store.Reveal(ctx, "onbekend")
	if got != nil || !errors.Is(err, ErrSecretNotFound) {
		t.Fatal("een onbekende naam moet ErrSecretNotFound en geen waarde geven")
	}
}

func openSecretTestDB(t *testing.T) (*sql.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "app.db")
	db, err := platform.OpenDB("sqlite:" + path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := platform.Migrate(db); err != nil {
		t.Fatal(err)
	}
	return db, path
}
