package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fosyxinstaller/features/cli"
	"fosyxinstaller/platform"
)

// Rechtgezet: exec zette alleen een vaste lijst sleutels uit env; extra sleutels (zoals APP_DBM_TIMEOUT) werden genegeerd, waardoor de database-wachttijd onbegrensd bleef en de test vastliep. Nu worden alle sleutels uit env gezet.
func exec(t *testing.T, env map[string]string, args ...string) (int, string, string) {
	t.Helper()
	for _, key := range []string{"APP_LANG", "APP_ADAPTER", "APP_SCENARIO", "FOSYX_PVE_TOKEN", "DB_DSN", "DATA_DIR", "APP_DBM_TIMEOUT"} {
		t.Setenv(key, env[key])
	}
	for key, value := range env {
		t.Setenv(key, value)
	}
	var out, errw bytes.Buffer
	code := cli.Run(args, &out, &errw, version)
	return code, out.String(), errw.String()
}

// De tests hieronder gebruiken de adapter-opties van 'host check' (--address): zonder die opties
// controleert 'host check' een geregistreerde host (zie host_check_test.go).

func TestHostCheckFake(t *testing.T) {
	code, out, errs := exec(t, nil, "--adapter", "fake", "host", "check", "--address", "demo.lan", "demo")
	if code != 0 || errs != "" {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	for _, want := range []string{"demo", "8.2.4", "Uitkomst: gereed"} {
		if !strings.Contains(out, want) {
			t.Errorf("mist %q in:\n%s", want, out)
		}
	}
}

func TestHostCheckScenarioVersionTooOld(t *testing.T) {
	code, _, errs := exec(t, nil, "--adapter", "fake", "--scenario", "versie-te-oud", "host", "check", "--address", "demo.lan", "demo")
	if code != 1 {
		t.Fatalf("code %d", code)
	}
	for _, want := range []string{"te oud", "Werk Proxmox bij"} {
		if !strings.Contains(errs, want) {
			t.Errorf("mist %q in %q", want, errs)
		}
	}
}

func TestScenarioViaEnvAndAfterCommand(t *testing.T) {
	if code, _, _ := exec(t, map[string]string{"APP_ADAPTER": "fake", "APP_SCENARIO": "versie-te-oud"}, "host", "check", "--address", "demo.lan", "demo"); code != 1 {
		t.Errorf("env: code %d", code)
	}
	if code, _, _ := exec(t, nil, "host", "check", "--address", "demo.lan", "--adapter", "fake", "demo", "--scenario", "rechten-ontbreken"); code != 1 {
		t.Errorf("vlaggen achteraan: code %d", code)
	}
}

func TestUnknownAdapter(t *testing.T) {
	code, _, errs := exec(t, nil, "--adapter", "onzin", "host", "check", "demo")
	if code != 2 || !strings.Contains(errs, "fake") || !strings.Contains(errs, "real") {
		t.Errorf("code %d, stderr %q", code, errs)
	}
	if code, _, _ := exec(t, map[string]string{"APP_ADAPTER": "onzin"}, "host", "check", "demo"); code != 2 {
		t.Errorf("env: code %d", code)
	}
}

func TestRealIsDefaultAndNeedsToken(t *testing.T) {
	code, _, errs := exec(t, nil, "host", "check", "--address", "demo.lan", "demo")
	if code != 2 || !strings.Contains(errs, "FOSYX_PVE_TOKEN") {
		t.Errorf("code %d, stderr %q", code, errs)
	}
}

func TestUnknownScenario(t *testing.T) {
	if code, _, _ := exec(t, nil, "--adapter", "fake", "--scenario", "bestaat-niet", "host", "check", "demo"); code != 2 {
		t.Errorf("code %d", code)
	}
}

func TestJSONOutput(t *testing.T) {
	code, out, _ := exec(t, nil, "--adapter", "fake", "--json", "host", "check", "--address", "demo.lan", "demo")
	var m map[string]any
	if code != 0 || json.Unmarshal([]byte(out), &m) != nil || m["ok"] != true || m["host"] != "demo" {
		t.Errorf("code %d, uitvoer %q", code, out)
	}
}

func TestHostCheckRequiresHostName(t *testing.T) {
	code, _, errs := exec(t, nil, "--adapter", "fake", "host", "check")
	if code != 2 || !strings.Contains(errs, "vraagt precies één hostnaam") {
		t.Errorf("code %d, stderr %q", code, errs)
	}
}

func TestVersion(t *testing.T) {
	code, out, errs := exec(t, nil, "version")
	if code != 0 || out != "app version "+version+"\n" || errs != "" {
		t.Errorf("code %d, stdout %q, stderr %q", code, out, errs)
	}
}

func TestHelp(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want []string
	}{
		{
			name: "help", args: []string{"help"},
			want: []string{"\n  status ", "\n  version ", "\n  help ", "\nVoorbeelden:\n", "\napp version --json\n"},
		},
		{
			name: "zonder argumenten",
			want: []string{"\n  status ", "\n  version ", "\n  help ", "\nVoorbeelden:\n", "\napp version --json\n"},
		},
		{
			name: "version --help", args: []string{"version", "--help"},
			want: []string{"Gebruik:\n  app version [--json]", "\nVoorbeelden:\n", "\napp version --json\n"},
		},
		{
			name: "status --help", args: []string{"status", "--help"},
			want: []string{"Gebruik:\n  app status [--json]", "\nVoorbeelden:\n", "\napp status --json\n"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, out, errs := exec(t, nil, tc.args...)
			if code != 0 || errs != "" {
				t.Fatalf("code %d, stderr %q", code, errs)
			}
			for _, want := range tc.want {
				if !strings.Contains(out, want) {
					t.Errorf("hulptekst mist %q:\n%s", want, out)
				}
			}
		})
	}
}

func TestCommandErrors(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		code    int
		message []string
	}{
		{name: "onbekend", args: []string{"onbekend"}, code: 2, message: []string{`onbekend commando "onbekend"`, "app help"}},
		{name: "onverwachte statusoptie", args: []string{"status", "--onzin"}, code: 2, message: []string{`onverwacht argument "--onzin"`, "app help"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, out, errs := exec(t, nil, tc.args...)
			if code != tc.code || out != "" {
				t.Errorf("code %d, verwacht %d, stdout %q", code, tc.code, out)
			}
			for _, want := range tc.message {
				if !strings.Contains(errs, want) {
					t.Errorf("stderr %q mist %q", errs, want)
				}
			}
		})
	}
}

func TestStatusCreatesDatabase(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")
	code, out, errs := exec(t, map[string]string{"DATA_DIR": dir}, "status")
	if code != 0 || out != "geen installaties\n" || errs != "" {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errs)
	}
	if info, err := os.Stat(filepath.Join(dir, "app.db")); err != nil || !info.Mode().IsRegular() {
		t.Fatalf("app.db is geen regulier bestand: %v", err)
	}
}

func TestStatusPreservesExistingInstallation(t *testing.T) {
	dir := t.TempDir()
	env := map[string]string{"DATA_DIR": dir}
	code, out, errs := exec(t, env, "status")
	if code != 0 || out != "geen installaties\n" || errs != "" {
		t.Fatalf("eerste uitvoering: code %d, stdout %q, stderr %q", code, out, errs)
	}

	db, err := platform.OpenDB("sqlite:" + filepath.Join(dir, "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec("INSERT INTO installaties (id, host_id) VALUES (?, ?)", 42, 17); err != nil {
		t.Fatal(err)
	}

	code, out, errs = exec(t, env, "status")
	if code != 0 || out != "1 installatie\n" || errs != "" {
		t.Fatalf("tweede uitvoering: code %d, stdout %q, stderr %q", code, out, errs)
	}
	var hostID int
	if err := db.QueryRow("SELECT host_id FROM installaties WHERE id = ?", 42).Scan(&hostID); err != nil || hostID != 17 {
		t.Fatalf("installatie 42: host-id %d, fout %v", hostID, err)
	}
}

func TestStatusUsesExplicitDSN(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "standaard")
	path := filepath.Join(root, "afwijkend", "ander.db")
	env := map[string]string{"DATA_DIR": dir, "DB_DSN": "sqlite:" + path}
	code, out, errs := exec(t, env, "status")
	if code != 0 || out != "geen installaties\n" || errs != "" {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errs)
	}
	if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
		t.Fatalf("DSN-bestand is geen regulier bestand: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "app.db")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("standaarddatabase moet ontbreken, stat-fout: %v", err)
	}
}

func TestStatusEmptyJSON(t *testing.T) {
	code, out, errs := exec(t, map[string]string{"DATA_DIR": t.TempDir()}, "status", "--json")
	if code != 0 || errs != "" || !json.Valid([]byte(out)) || strings.TrimSpace(out) != `{"installaties":[]}` {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errs)
	}
}

func TestStatusRejectsInvalidDSN(t *testing.T) {
	dir := t.TempDir()
	env := map[string]string{"DATA_DIR": dir, "DB_DSN": "postgres://localhost/ander"}
	code, out, errs := exec(t, env, "status")
	if code != 1 || out != "" || !strings.Contains(errs, "DB_DSN") || !strings.Contains(errs, "sqlite:<pad>") {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errs)
	}
	if _, err := os.Stat(filepath.Join(dir, "app.db")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("standaarddatabase moet ontbreken, stat-fout: %v", err)
	}
}
