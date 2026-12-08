package cli

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"fosyxinstaller/features/secrets"
)

const testMasterKey = "000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f"

func TestAdminPasswordSource(t *testing.T) {
	cases := []struct {
		ref  string
		want secrets.AdminPasswordSource
	}{
		{"env:FOSYX_ADMIN_PASSWORD", secrets.AdminPasswordSource{Env: "FOSYX_ADMIN_PASSWORD"}},
		{"file:/run/pw.txt", secrets.AdminPasswordSource{File: "/run/pw.txt"}},
		{"secret:admin-password", secrets.AdminPasswordSource{}},
		{"", secrets.AdminPasswordSource{}},
	}
	for _, c := range cases {
		if got := adminPasswordSource(c.ref); got != c.want {
			t.Errorf("%q: %+v, wil %+v", c.ref, got, c.want)
		}
	}
}

func testService(t *testing.T) *secrets.Service {
	t.Helper()
	t.Setenv("APP_MASTER_KEY", testMasterKey)
	svc, err := secrets.NewService()
	if err != nil {
		t.Fatal(err)
	}
	return svc
}

func TestResolveCorePasswordFromEnvStoresNothing(t *testing.T) {
	svc := testService(t)
	path := filepath.Join(t.TempDir(), adminPasswordFile)
	getenv := func(k string) string {
		if k == "MIJN_WW" {
			return "uit-omgeving-1\n"
		}
		return ""
	}
	pw, generated, err := resolveCorePassword(svc, "env:MIJN_WW", path, getenv, os.ReadFile)
	if err != nil || pw != "uit-omgeving-1" || generated {
		t.Fatalf("pw %q generated %v err %v", pw, generated, err)
	}
	if _, err := os.Stat(path); err == nil {
		t.Error("bestand mag niet bestaan bij een wachtwoord uit een bron")
	}
}

func TestResolveCorePasswordGeneratedIsEncryptedAndReused(t *testing.T) {
	svc := testService(t)
	path := filepath.Join(t.TempDir(), adminPasswordFile)
	noEnv := func(string) string { return "" }
	pw, generated, err := resolveCorePassword(svc, "secret:admin-password", path, noEnv, os.ReadFile)
	if err != nil || !generated || len(pw) != secrets.AdminPasswordLength {
		t.Fatalf("pw %q generated %v err %v", pw, generated, err)
	}
	data, err := os.ReadFile(path)
	if err != nil || len(data) == 0 || strings.Contains(string(data), pw) {
		t.Fatalf("bestand: %v, leesbaar wachtwoord: %v", err, strings.Contains(string(data), pw))
	}
	again, generated, err := resolveCorePassword(svc, "", path, noEnv, os.ReadFile)
	if err != nil || again != pw || !generated {
		t.Errorf("hergebruik: %q (%v, %v), wil %q", again, generated, err, pw)
	}
}

func TestResolveCorePasswordCorruptStoredFileFails(t *testing.T) {
	svc := testService(t)
	path := filepath.Join(t.TempDir(), adminPasswordFile)
	if err := os.WriteFile(path, []byte("geen-geldige-ciphertext"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := resolveCorePassword(svc, "", path, func(string) string { return "" }, os.ReadFile); err == nil {
		t.Error("een kapot bestand moet een fout geven, geen nieuw wachtwoord")
	}
}

func TestExtractShowAdminPassword(t *testing.T) {
	cases := []struct {
		in   []string
		rest []string
		show bool
	}{
		{[]string{"--config", "a.json", "--show-admin-password", "--yes"}, []string{"--config", "a.json", "--yes"}, true},
		{[]string{"--config", "a.json"}, []string{"--config", "a.json"}, false},
		{[]string{"-show-admin-password=false", "--yes"}, []string{"--yes"}, false},
		{[]string{"--show-admin-password=true"}, []string{}, true},
	}
	for _, c := range cases {
		rest, show := extractShowAdminPassword(c.in)
		if !reflect.DeepEqual(rest, c.rest) || show != c.show {
			t.Errorf("%v: %v %v, wil %v %v", c.in, rest, show, c.rest, c.show)
		}
	}
}

func TestFormatAdminPasswordNote(t *testing.T) {
	path := "/data/admin-password.enc"
	if got := formatAdminPasswordNote(adminPasswordNote{Show: true, Path: path}); got != "" {
		t.Errorf("zonder wachtwoord: %q", got)
	}
	hidden := formatAdminPasswordNote(adminPasswordNote{Password: "Geheim123", Path: path})
	if strings.Contains(hidden, "Geheim123") || !strings.Contains(hidden, path) {
		t.Errorf("zonder vlag: %q", hidden)
	}
	shown := formatAdminPasswordNote(adminPasswordNote{Show: true, Password: "Geheim123", Path: path})
	if strings.Count(shown, "Geheim123") != 1 || !strings.Contains(shown, "Beheerderswachtwoord: Geheim123") {
		t.Errorf("met vlag: %q", shown)
	}
}
