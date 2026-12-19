package hosts

import (
	"context"
	"errors"
	"testing"
)

func connSpec() ConnectedSpec {
	return ConnectedSpec{Name: "pve1", Address: "192.168.1.10", Port: 8006, TokenID: "root@pam!fosyx-core"}
}

func TestEnsureConnectedCreatesOneRecordWithoutSecret(t *testing.T) {
	repo, fs, _ := newRepo(t)
	ctx := context.Background()
	h, err := repo.EnsureConnected(ctx, connSpec())
	if err != nil || h.Status != StatusConnected || h.Port != 8006 || h.AuthType != AuthToken || h.TokenID != "root@pam!fosyx-core" {
		t.Fatalf("EnsureConnected: %+v, %v", h, err)
	}
	if h.SecretName != "" || len(fs.data) != 0 {
		t.Errorf("geen geheim verwacht: %q %v", h.SecretName, fs.data)
	}
	if _, err := repo.EnsureConnected(ctx, connSpec()); err != nil {
		t.Fatal(err)
	}
	list, _ := repo.List(ctx)
	if len(list) != 1 || list[0].Status != StatusConnected {
		t.Errorf("tweede run: %+v", list)
	}
}

func TestEnsureConnectedUpdatesExistingByNameOrAddress(t *testing.T) {
	for _, spec := range []ConnectedSpec{
		{Name: "pve1", Address: "9.9.9.9", TokenID: "t"},
		{Name: "andere", Address: "1.2.3.4", TokenID: "t"},
	} {
		repo, _, _ := newRepo(t)
		ctx := context.Background()
		in := validInput()
		in.Name, in.Address = "pve1", "1.2.3.4"
		if _, err := repo.Add(ctx, in); err != nil {
			t.Fatal(err)
		}
		if _, err := repo.EnsureConnected(ctx, spec); err != nil {
			t.Fatal(err)
		}
		list, _ := repo.List(ctx)
		if len(list) != 1 || list[0].Status != StatusConnected || list[0].SecretName == "" {
			t.Errorf("%+v: %+v", spec, list)
		}
	}
}

func TestEnsureConnectedAdoptsSingleCERecord(t *testing.T) {
	repo, _, _ := newRepo(t)
	ctx := context.Background()
	in := validInput()
	in.Name, in.Address = "pve1", "pve.lan"
	if _, err := repo.Add(ctx, in); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.EnsureConnected(ctx, connSpec()); err != nil {
		t.Fatalf("geen limietfout verwacht: %v", err)
	}
	list, _ := repo.List(ctx)
	if len(list) != 1 || list[0].Name != "pve1" || list[0].Address != "pve.lan" || list[0].Status != StatusConnected {
		t.Errorf("record: %+v", list)
	}
}

func TestSetStatusUnknownNameAndFindMatch(t *testing.T) {
	repo, _, _ := newRepo(t)
	if err := repo.SetStatus(context.Background(), "nope", StatusConnected); !errors.Is(err, ErrHostNotFound) {
		t.Errorf("verwacht ErrHostNotFound, kreeg %v", err)
	}
	list := []Host{{Name: "a", Address: "1"}, {Name: "b", Address: "2"}}
	if h, ok := FindMatch(list, "zzz", "2"); !ok || h.Name != "b" {
		t.Errorf("FindMatch op adres: %+v %v", h, ok)
	}
	if _, ok := FindMatch(list, "c", "3"); ok {
		t.Error("geen match verwacht")
	}
}
