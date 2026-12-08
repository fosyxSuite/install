package secrets

import (
	"context"
	"errors"
	"testing"
)

func TestDeleteRemovesSecretAndIsIdempotent(t *testing.T) {
	db, _ := openSecretTestDB(t)
	store := NewRepository(db, startService(t), nil)
	ctx := context.Background()
	if err := store.Set(ctx, "a", []byte("1")); err != nil {
		t.Fatal(err)
	}
	if err := store.Set(ctx, "b", []byte("2")); err != nil {
		t.Fatal(err)
	}
	if err := store.Delete(ctx, "a"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Reveal(ctx, "a"); !errors.Is(err, ErrSecretNotFound) {
		t.Errorf("a moet weg zijn, kreeg %v", err)
	}
	if got, err := store.Reveal(ctx, "b"); err != nil || string(got) != "2" {
		t.Errorf("b moet blijven: %q, %v", got, err)
	}
	if err := store.Delete(ctx, "a"); err != nil {
		t.Errorf("tweede Delete moet slagen: %v", err)
	}
}

func TestDeleteRejectsInvalidName(t *testing.T) {
	db, _ := openSecretTestDB(t)
	store := NewRepository(db, startService(t), nil)
	if err := store.Delete(context.Background(), "../x"); err == nil {
		t.Error("ongeldige naam moet een fout geven")
	}
}
