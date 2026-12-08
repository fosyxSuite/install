package secrets

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
)

const testHexKey = "000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f"

func TestGenerateDBPasswordIsLongAndDifferent(t *testing.T) {
	a, err := GenerateDBPassword()
	if err != nil {
		t.Fatal(err)
	}
	b, err := GenerateDBPassword()
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		t.Fatal("twee wachtwoorden zijn gelijk")
	}
	if len(a) < 24 || len(b) < 24 {
		t.Fatalf("te kort: %d en %d", len(a), len(b))
	}
}

func TestDBPasswordRoundTripPerInstallation(t *testing.T) {
	t.Setenv("APP_MASTER_KEY", testHexKey)
	db, _ := openSecretTestDB(t)
	repo := NewRepository(db, startService(t), nil)
	ctx := context.Background()

	if err := repo.SetDBPassword(ctx, "inst1", "origineel-wachtwoord-123456"); err != nil {
		t.Fatal(err)
	}
	if err := repo.SetDBPassword(ctx, "inst2", "ander-wachtwoord-1234567890"); err != nil {
		t.Fatal(err)
	}
	got, err := repo.GetDBPassword(ctx, "inst1")
	if err != nil || got != "origineel-wachtwoord-123456" {
		t.Fatalf("terugleest: %q, %v", got, err)
	}
	if _, err := repo.GetDBPassword(ctx, "inst3"); !errors.Is(err, ErrSecretNotFound) {
		t.Fatalf("verwacht ErrSecretNotFound, kreeg %v", err)
	}
}

func TestDBPasswordRejectsEmptyInput(t *testing.T) {
	t.Setenv("APP_MASTER_KEY", testHexKey)
	db, _ := openSecretTestDB(t)
	repo := NewRepository(db, startService(t), nil)
	if err := repo.SetDBPassword(context.Background(), "inst1", ""); err == nil {
		t.Fatal("leeg wachtwoord moet falen")
	}
	if err := repo.SetDBPassword(context.Background(), "", "x"); err == nil {
		t.Fatal("lege installatie moet falen")
	}
}

func TestDBPasswordIsNotReadableInSQLite(t *testing.T) {
	t.Setenv("APP_MASTER_KEY", testHexKey)
	db, _ := openSecretTestDB(t)
	repo := NewRepository(db, startService(t), nil)
	pw := "Zeer-Geheim-Wachtwoord-98765"
	if err := repo.SetDBPassword(context.Background(), "inst1", pw); err != nil {
		t.Fatal(err)
	}
	var raw []byte
	row := db.QueryRow(`SELECT ciphertext FROM secrets WHERE name = ?`, "db-password.inst1")
	if err := row.Scan(&raw); err != nil {
		t.Fatal(err)
	}
	if len(raw) == 0 || bytes.Contains(raw, []byte(pw)) || strings.Contains(string(raw), "Geheim") {
		t.Fatal("ruwe waarde bevat het wachtwoord leesbaar")
	}
}
