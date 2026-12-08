package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fosyxinstaller/features/cli"
)

const secretTestValue = "tok-9f3c1d7a-geheim"

// secretCLI voert `app <args>` uit met een eigen DATA_DIR en geeft code, stdout, stderr en de datamap terug.
func secretCLI(t *testing.T, dir string, stdin string, args ...string) (int, string, string) {
	t.Helper()
	t.Setenv("DATA_DIR", dir)
	for _, key := range []string{"APP_LANG", "DB_DSN", "APP_ADAPTER", "APP_SCENARIO", "FOSYX_PVE_TOKEN"} {
		t.Setenv(key, "")
	}
	var out, errw bytes.Buffer
	code := cli.RunWithInput(args, strings.NewReader(stdin), &out, &errw, "test")
	return code, out.String(), errw.String()
}

func secretKeyEnv(t *testing.T) {
	t.Helper()
	t.Setenv("APP_MASTER_KEY", strings.Repeat("ab", 32))
}

func readSecretLog(t *testing.T, dir string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, "app.log"))
	if err != nil {
		t.Fatalf("logboek lezen: %v", err)
	}
	return string(data)
}

func TestSecretSetFromStdinShowsNoValue(t *testing.T) {
	secretKeyEnv(t)
	dir := t.TempDir()
	code, out, errs := secretCLI(t, dir, secretTestValue+"\n", "secret", "set", "demo", "-")
	if code != 0 || errs != "" {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	if !strings.Contains(out, "opgeslagen") || strings.Contains(out, secretTestValue) {
		t.Errorf("stdout: %q", out)
	}
	if log := readSecretLog(t, dir); strings.Contains(log, secretTestValue) {
		t.Errorf("logboek bevat het geheim: %q", log)
	}
}

func TestSecretListShowsOnlyNamesAndDates(t *testing.T) {
	secretKeyEnv(t)
	dir := t.TempDir()
	if code, _, errs := secretCLI(t, dir, secretTestValue, "secret", "set", "demo", "-"); code != 0 {
		t.Fatalf("set: code %d, %q", code, errs)
	}
	code, out, errs := secretCLI(t, dir, "", "secret", "list")
	if code != 0 || errs != "" || !strings.Contains(out, "demo") || strings.Contains(out, secretTestValue) {
		t.Fatalf("text: code %d, stdout %q, stderr %q", code, out, errs)
	}
	code, out, errs = secretCLI(t, dir, "", "secret", "list", "--json")
	if code != 0 || errs != "" || strings.Contains(out, secretTestValue) {
		t.Fatalf("json: code %d, stdout %q, stderr %q", code, out, errs)
	}
	var items []map[string]any
	if err := json.Unmarshal([]byte(out), &items); err != nil || len(items) != 1 {
		t.Fatalf("json ongeldig: %v, %q", err, out)
	}
	if len(items[0]) != 2 || items[0]["name"] != "demo" || items[0]["created_at"] == nil {
		t.Errorf("verwacht alleen name en created_at: %v", items[0])
	}
}

func TestSecretListEmptyJSONIsArray(t *testing.T) {
	secretKeyEnv(t)
	code, out, _ := secretCLI(t, t.TempDir(), "", "secret", "list", "--json")
	if code != 0 || strings.TrimSpace(out) != "[]" {
		t.Errorf("code %d, stdout %q", code, out)
	}
}

func TestSecretIsNotReadableInSQLiteFile(t *testing.T) {
	secretKeyEnv(t)
	dir := t.TempDir()
	if code, _, errs := secretCLI(t, dir, secretTestValue, "secret", "set", "demo", "-"); code != 0 {
		t.Fatalf("set: code %d, %q", code, errs)
	}
	files, _ := filepath.Glob(filepath.Join(dir, "app.db*"))
	if len(files) == 0 {
		t.Fatal("geen SQLite-bestand gevonden")
	}
	sawName := false
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(data, []byte(secretTestValue)) {
			t.Errorf("%s bevat het geheim leesbaar", file)
		}
		sawName = sawName || bytes.Contains(data, []byte("demo"))
	}
	if !sawName {
		t.Error("de naam van het geheim ontbreekt in de database")
	}
}

func TestSecretErrorWithSecretInInputLeaksNowhere(t *testing.T) {
	// Ongeldige hoofdsleutel: het opslaan mislukt nadat het geheim al gelezen is.
	badKey := "ongeldige-sleutel-qz81"
	t.Setenv("APP_MASTER_KEY", badKey)
	dir := t.TempDir()
	code, out, errs := secretCLI(t, dir, secretTestValue+"\n", "secret", "set", "demo", "-")
	if code != 1 {
		t.Fatalf("code %d, verwacht 1; stderr %q", code, errs)
	}
	log := readSecretLog(t, dir)
	if log == "" || errs == "" {
		t.Errorf("verwacht een foutmelding en een logregel: stderr %q, log %q", errs, log)
	}
	for name, text := range map[string]string{"stdout": out, "stderr": errs, "logboek": log} {
		if strings.Contains(text, secretTestValue) || strings.Contains(text, badKey) {
			t.Errorf("%s bevat een geheim: %q", name, text)
		}
	}
}

func TestSecretRejectsValueAsFlag(t *testing.T) {
	secretKeyEnv(t)
	dir := t.TempDir()
	for _, args := range [][]string{
		{"secret", "set", "demo", "--value", secretTestValue},
		{"secret", "set", "demo", secretTestValue},
		{"secret", "set", "demo"},
	} {
		code, out, errs := secretCLI(t, dir, "", args...)
		if code != 2 {
			t.Errorf("%v: code %d, verwacht 2", args, code)
		}
		if strings.Contains(out+errs+readSecretLog(t, dir), secretTestValue) {
			t.Errorf("%v: het geheim komt in de uitvoer voor", args)
		}
	}
}

func TestSecretSetFromFileAndEnv(t *testing.T) {
	secretKeyEnv(t)
	dir := t.TempDir()
	file := filepath.Join(t.TempDir(), "token.txt")
	if err := os.WriteFile(file, []byte(secretTestValue+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SECRET_TEST_SRC", secretTestValue)
	for _, args := range [][]string{
		{"secret", "set", "uitbestand", "--file", file},
		{"secret", "set", "uitenv", "--env", "SECRET_TEST_SRC"},
	} {
		code, out, errs := secretCLI(t, dir, "", args...)
		if code != 0 || !strings.Contains(out, "opgeslagen") || strings.Contains(out+errs, secretTestValue) {
			t.Errorf("%v: code %d, stdout %q, stderr %q", args, code, out, errs)
		}
	}
	_, out, _ := secretCLI(t, dir, "", "secret", "list")
	if !strings.Contains(out, "uitbestand") || !strings.Contains(out, "uitenv") {
		t.Errorf("lijst: %q", out)
	}
}
