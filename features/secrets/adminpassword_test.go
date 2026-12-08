package secrets

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func adminTestService(t *testing.T) *Service {
	t.Helper()
	t.Setenv("APP_MASTER_KEY", testHexKey)
	return startService(t)
}

func TestGenerateAdminPasswordIsLongAndDifferent(t *testing.T) {
	a, err := GenerateAdminPassword()
	if err != nil {
		t.Fatal(err)
	}
	b, err := GenerateAdminPassword()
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

func TestResolveAdminPasswordFromSourceGeneratesAndStoresNothing(t *testing.T) {
	svc := adminTestService(t)
	dir := t.TempDir()
	store := filepath.Join(dir, "admin.enc")
	secretFile := filepath.Join(dir, "pw.txt")
	if err := os.WriteFile(secretFile, []byte("uit-bestand-123\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	getenv := func(k string) string {
		if k == "ADMIN_PW" {
			return "uit-omgeving-456"
		}
		return ""
	}
	cases := []struct {
		name string
		src  AdminPasswordSource
		want string
	}{
		{"omgeving", AdminPasswordSource{Env: "ADMIN_PW"}, "uit-omgeving-456"},
		{"bestand", AdminPasswordSource{File: secretFile}, "uit-bestand-123"},
		{"omgeving wint van bestand", AdminPasswordSource{Env: "ADMIN_PW", File: secretFile}, "uit-omgeving-456"},
	}
	for _, c := range cases {
		got, generated, err := ResolveAdminPassword(svc, c.src, store, getenv, os.ReadFile)
		if err != nil || generated || got != c.want {
			t.Fatalf("%s: %q %v %v", c.name, got, generated, err)
		}
		if _, err := os.Stat(store); !os.IsNotExist(err) {
			t.Fatalf("%s: er is toch iets bewaard", c.name)
		}
	}
}

func TestResolveAdminPasswordEmptyEnvFallsBackToGenerated(t *testing.T) {
	svc := adminTestService(t)
	store := filepath.Join(t.TempDir(), "admin.enc")
	src := AdminPasswordSource{Env: "LEEG"}
	got, generated, err := ResolveAdminPassword(svc, src, store, func(string) string { return "" }, os.ReadFile)
	if err != nil || !generated || len(got) < 24 {
		t.Fatalf("%q %v %v", got, generated, err)
	}
}

func TestResolveAdminPasswordUnreadableFileFails(t *testing.T) {
	svc := adminTestService(t)
	src := AdminPasswordSource{File: filepath.Join(t.TempDir(), "bestaat-niet")}
	store := filepath.Join(t.TempDir(), "admin.enc")
	if _, _, err := ResolveAdminPassword(svc, src, store, func(string) string { return "" }, os.ReadFile); err == nil {
		t.Fatal("onleesbaar bronbestand moet falen")
	}
}

func TestGeneratedAdminPasswordIsStoredEncryptedAndRevealed(t *testing.T) {
	svc := adminTestService(t)
	store := filepath.Join(t.TempDir(), "sub", "admin.enc")
	pw, generated, err := ResolveAdminPassword(svc, AdminPasswordSource{}, store, func(string) string { return "" }, os.ReadFile)
	if err != nil || !generated {
		t.Fatalf("%v %v", generated, err)
	}
	raw, err := os.ReadFile(store)
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) == 0 || bytes.Contains(raw, []byte(pw)) {
		t.Fatal("wachtwoord staat leesbaar in het bestand")
	}
	got, err := RevealAdminPassword(svc, store)
	if err != nil || got != pw {
		t.Fatalf("terugleest: %q, %v", got, err)
	}
}

func TestRevealAdminPasswordMissingFile(t *testing.T) {
	svc := adminTestService(t)
	_, err := RevealAdminPassword(svc, filepath.Join(t.TempDir(), "weg.enc"))
	if !errors.Is(err, ErrAdminPasswordNotFound) {
		t.Fatalf("verwacht ErrAdminPasswordNotFound, kreeg %v", err)
	}
}

func TestRevealAdminPasswordCorruptFileFails(t *testing.T) {
	svc := adminTestService(t)
	store := filepath.Join(t.TempDir(), "admin.enc")
	if err := os.WriteFile(store, []byte("geen-geldige-ciphertext-xxxxxxxxxxxxxxxxxxxx"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := RevealAdminPassword(svc, store); err == nil {
		t.Fatal("corrupt bestand moet falen")
	}
}
