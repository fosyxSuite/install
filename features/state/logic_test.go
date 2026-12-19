package state

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseDSN(t *testing.T) {
	for _, tc := range []struct {
		name string
		dsn  string
		path string
	}{
		{name: "absoluut pad", dsn: "sqlite:/var/lib/app.db", path: "/var/lib/app.db"},
		{name: "relatief pad met spaties", dsn: "sqlite:data map/app.db", path: "data map/app.db"},
		{name: "Windows-pad", dsn: `sqlite:C:\Data\app.db`, path: `C:\Data\app.db`},
		{name: "ander protocol", dsn: "postgres://localhost/app"},
		{name: "zonder voorvoegsel", dsn: "app.db"},
		{name: "ontbrekend pad", dsn: "sqlite:"},
		{name: "leeg"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path, err := ParseDSN(tc.dsn)
			if tc.path == "" {
				if path != "" || err == nil || !strings.Contains(err.Error(), "sqlite:<pad>") {
					t.Fatalf("pad %q, fout %v, verwacht uitleg over sqlite:<pad>", path, err)
				}
				return
			}
			if err != nil || path != tc.path {
				t.Fatalf("pad %q, fout %v, verwacht %q", path, err, tc.path)
			}
		})
	}
}

func TestResolveDBPath(t *testing.T) {
	root := t.TempDir()
	t.Setenv("HOME", filepath.Join(root, "home"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "xdg"))
	t.Setenv("APPDATA", filepath.Join(root, "appdata"))
	configDir, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}

	dataDir := filepath.Join(root, "data")
	customPath := filepath.Join(root, "anders", "installaties.db")
	for _, tc := range []struct {
		name string
		dsn  string
		dir  string
		want string
	}{
		{name: "gebruikersconfiguratiemap", want: filepath.Join(configDir, "app", "app.db")},
		{name: "DATA_DIR", dir: dataDir, want: filepath.Join(dataDir, "app.db")},
		{name: "DSN heeft voorrang", dsn: "sqlite:" + customPath, dir: filepath.Join(root, "ongebruikt"), want: customPath},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := map[string]string{"DB_DSN": tc.dsn, "DATA_DIR": tc.dir}
			path, err := ResolveDBPath(func(key string) string { return env[key] })
			if err != nil || path != tc.want {
				t.Fatalf("pad %q, fout %v, verwacht %q", path, err, tc.want)
			}
			info, err := os.Stat(filepath.Dir(path))
			if err != nil || !info.IsDir() {
				t.Fatalf("bovenliggende map van %q ontbreekt: %v", path, err)
			}
		})
	}
}

func TestResolveDBPathReportsErrors(t *testing.T) {
	file := filepath.Join(t.TempDir(), "bestand")
	if err := os.WriteFile(file, []byte("inhoud"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		env  map[string]string
		want string
	}{
		{name: "ongeldige DSN heeft voorrang", env: map[string]string{"DB_DSN": "mariadb:db", "DATA_DIR": t.TempDir()}, want: "sqlite:<pad>"},
		{name: "bestand blokkeert de map", env: map[string]string{"DATA_DIR": filepath.Join(file, "data")}, want: "Databasemap"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path, err := ResolveDBPath(func(key string) string { return tc.env[key] })
			if path != "" || err == nil || !strings.Contains(strings.ToLower(err.Error()), strings.ToLower(tc.want)) {
				t.Fatalf("pad %q, fout %v, verwacht melding met %q", path, err, tc.want)
			}
		})
	}
}

func TestStatusFormats(t *testing.T) {
	for _, tc := range []struct {
		name string
		n    int
		text string
		json string
	}{
		{name: "leeg", n: 0, text: "geen installaties", json: `{"installaties":[]}`},
		{name: "één", n: 1, text: "1 installatie", json: `{"aantal":1}`},
		{name: "meerdere", n: 12, text: "12 installaties", json: `{"aantal":12}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := FormatStatus(tc.n); got != tc.text {
				t.Errorf("tekst %q, verwacht %q", got, tc.text)
			}
			if got := StatusJSON(tc.n); !json.Valid([]byte(got)) || got != tc.json {
				t.Errorf("JSON %q, verwacht %q", got, tc.json)
			}
		})
	}
}
