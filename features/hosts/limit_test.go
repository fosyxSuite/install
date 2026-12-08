package hosts

import (
	"context"
	"errors"
	"testing"
)

func addNamed(r *Repository, name string) error {
	_, err := r.Add(context.Background(), AddInput{Name: name, Address: "10.0.0.5", Port: 8006,
		AuthType: AuthToken, TokenID: "root@pam!fosyx", Secret: []byte("geheim-" + name)})
	return err
}

func TestWithLimitAllowsUpToMaximum(t *testing.T) {
	r, _, _ := newRepo(t)
	r.WithLimit(2)
	if err := addNamed(r, "pve1"); err != nil {
		t.Fatal(err)
	}
	if err := addNamed(r, "pve2"); err != nil {
		t.Fatalf("tweede host: %v", err)
	}
	if err := addNamed(r, "pve3"); !errors.Is(err, ErrLicenseLimit) {
		t.Errorf("derde host: %v", err)
	}
}

func TestWithoutLimitOrBelowMinimumStaysAtOneHost(t *testing.T) {
	for _, n := range []int{-1, 0, 1} {
		r, _, _ := newRepo(t)
		r.WithLimit(n)
		if err := addNamed(r, "pve1"); err != nil {
			t.Fatal(err)
		}
		if err := addNamed(r, "pve2"); !errors.Is(err, ErrHostLimit) {
			t.Errorf("limiet %d: %v", n, err)
		}
	}
}

func TestExistingNameBeatsLimit(t *testing.T) {
	r, _, _ := newRepo(t)
	r.WithLimit(3)
	_ = addNamed(r, "pve1")
	if err := addNamed(r, "pve1"); !errors.Is(err, ErrHostExists) {
		t.Errorf("dubbele naam: %v", err)
	}
}
