package hosts

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"fosyxinstaller/platform"
)

type fakeStore struct {
	data   map[string][]byte
	setErr error
	delErr error
}

func (f *fakeStore) Set(_ context.Context, name string, value []byte) error {
	if f.setErr != nil {
		return f.setErr
	}
	f.data[name] = append([]byte(nil), value...)
	return nil
}

func (f *fakeStore) Delete(_ context.Context, name string) error {
	if f.delErr != nil {
		return f.delErr
	}
	delete(f.data, name)
	return nil
}

func newRepo(t *testing.T) (*Repository, *fakeStore, *sql.DB) {
	t.Helper()
	db, err := platform.OpenDB("sqlite::memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := platform.Migrate(db); err != nil {
		t.Fatal(err)
	}
	fs := &fakeStore{data: map[string][]byte{}}
	return NewRepository(db, fs), fs, db
}

func TestMigrationExtendsExistingHostsTable(t *testing.T) {
	_, _, db := newRepo(t)
	if _, err := db.Exec(`INSERT INTO hosts (naam, adres) VALUES ('oud', '1.2.3.4')`); err != nil {
		t.Fatal(err)
	}
	var poort int
	var auth, tokenID, secret, status string
	err := db.QueryRow(`SELECT poort, auth_type, token_id, secret_name, status FROM hosts WHERE naam = 'oud'`).
		Scan(&poort, &auth, &tokenID, &secret, &status)
	if err != nil || poort != 8006 || auth != "token" || status != "onbekend" {
		t.Fatalf("kolommen of standaardwaarden kloppen niet: %v %d %s %s", err, poort, auth, status)
	}
	if _, err := db.Exec(`INSERT INTO hosts (naam, adres) VALUES ('oud', 'x')`); err == nil {
		t.Error("naam moet uniek zijn")
	}
}

func TestAddStoresHostAndSecret(t *testing.T) {
	repo, fs, _ := newRepo(t)
	ctx := context.Background()
	h, err := repo.Add(ctx, validInput())
	if err != nil || h.ID == 0 || h.SecretName != "host-pve1-token" || h.Status != StatusUnknown {
		t.Fatalf("Add: %+v, %v", h, err)
	}
	if string(fs.data["host-pve1-token"]) != "geheim" {
		t.Error("geheim niet opgeslagen")
	}
	list, err := repo.List(ctx)
	if err != nil || len(list) != 1 || list[0].Name != "pve1" || list[0].Address != "10.0.0.5" ||
		list[0].Port != 8006 || list[0].AuthType != AuthToken || list[0].TokenID != "root@pam!fosyx" {
		t.Fatalf("List: %+v, %v", list, err)
	}
}

func TestListEmptyIsNotNil(t *testing.T) {
	repo, _, _ := newRepo(t)
	list, err := repo.List(context.Background())
	if err != nil || list == nil || len(list) != 0 {
		t.Errorf("List: %#v, %v", list, err)
	}
}

func TestAddSecondHostIsRefused(t *testing.T) {
	repo, fs, _ := newRepo(t)
	ctx := context.Background()
	if _, err := repo.Add(ctx, validInput()); err != nil {
		t.Fatal(err)
	}
	second := validInput()
	second.Name = "pve2"
	if _, err := repo.Add(ctx, second); !errors.Is(err, ErrHostLimit) {
		t.Fatalf("verwacht ErrHostLimit, kreeg %v", err)
	}
	if len(fs.data) != 1 {
		t.Errorf("er blijft een los geheim achter: %v", fs.data)
	}
}

func TestAddDuplicateNameLeavesNoLooseSecret(t *testing.T) {
	repo, fs, _ := newRepo(t)
	ctx := context.Background()
	if _, err := repo.Add(ctx, validInput()); err != nil {
		t.Fatal(err)
	}
	dup := validInput()
	dup.Secret = []byte("ander")
	if _, err := repo.Add(ctx, dup); !errors.Is(err, ErrHostExists) {
		t.Fatalf("verwacht ErrHostExists, kreeg %v", err)
	}
	if len(fs.data) != 1 || string(fs.data["host-pve1-token"]) != "geheim" {
		t.Errorf("geheim veranderd of los geheim: %v", fs.data)
	}
}

func TestAddSecretFailureLeavesNoRow(t *testing.T) {
	repo, fs, _ := newRepo(t)
	fs.setErr = errors.New("opslag stuk")
	if _, err := repo.Add(context.Background(), validInput()); !errors.Is(err, ErrSecretStore) {
		t.Fatalf("verwacht ErrSecretStore, kreeg %v", err)
	}
	if list, _ := repo.List(context.Background()); len(list) != 0 {
		t.Errorf("er mag geen rij zijn: %+v", list)
	}
}

func TestAddRowFailureRemovesSecret(t *testing.T) {
	repo, fs, db := newRepo(t)
	if _, err := db.Exec(`CREATE TRIGGER stop BEFORE INSERT ON hosts BEGIN SELECT RAISE(ABORT, 'nee'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Add(context.Background(), validInput()); !errors.Is(err, ErrHostStore) {
		t.Fatalf("verwacht ErrHostStore, kreeg %v", err)
	}
	if len(fs.data) != 0 {
		t.Errorf("geheim moet opgeruimd zijn: %v", fs.data)
	}
}

func TestAddRejectsInvalidInput(t *testing.T) {
	repo, fs, _ := newRepo(t)
	in := validInput()
	in.Address = ""
	if _, err := repo.Add(context.Background(), in); !errors.Is(err, ErrInvalidHost) || len(fs.data) != 0 {
		t.Errorf("fout %v, geheimen %v", err, fs.data)
	}
}

func TestRemoveDeletesHostAndSecret(t *testing.T) {
	repo, fs, _ := newRepo(t)
	ctx := context.Background()
	if _, err := repo.Add(ctx, validInput()); err != nil {
		t.Fatal(err)
	}
	if err := repo.Remove(ctx, "pve1"); err != nil {
		t.Fatal(err)
	}
	if list, _ := repo.List(ctx); len(list) != 0 || len(fs.data) != 0 {
		t.Errorf("host of geheim niet verwijderd: %+v %v", list, fs.data)
	}
	if err := repo.Remove(ctx, "pve1"); !errors.Is(err, ErrHostNotFound) {
		t.Errorf("verwacht ErrHostNotFound, kreeg %v", err)
	}
}

func TestRemoveKeepsRowWhenSecretDeleteFails(t *testing.T) {
	repo, fs, _ := newRepo(t)
	ctx := context.Background()
	if _, err := repo.Add(ctx, validInput()); err != nil {
		t.Fatal(err)
	}
	fs.delErr = errors.New("stuk")
	if err := repo.Remove(ctx, "pve1"); !errors.Is(err, ErrSecretStore) {
		t.Fatalf("verwacht ErrSecretStore, kreeg %v", err)
	}
	if list, _ := repo.List(ctx); len(list) != 1 {
		t.Error("de rij moet blijven zodat opnieuw proberen kan")
	}
}
