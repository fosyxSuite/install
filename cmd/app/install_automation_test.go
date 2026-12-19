package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fosyxinstaller/features/cli"
)

// execIn is exec met een eigen stdin.
func execIn(t *testing.T, env map[string]string, stdin io.Reader, args ...string) (int, string, string) {
	t.Helper()
	for _, key := range []string{"APP_LANG", "APP_ADAPTER", "APP_SCENARIO", "FOSYX_PVE_TOKEN", "DB_DSN", "DATA_DIR", "APP_COREDB_TIMEOUT"} {
		t.Setenv(key, env[key])
	}
	for key, value := range env {
		t.Setenv(key, value)
	}
	var out, errw bytes.Buffer
	code := cli.RunWithInput(args, stdin, &out, &errw, version)
	return code, out.String(), errw.String()
}

func devNull(t *testing.T) *os.File {
	t.Helper()
	f, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	return f
}

type automationDoc struct {
	Status     string `json:"status"`
	URL        string `json:"url"`
	FailedStep string `json:"failed_step"`
	Stappen    []struct {
		Name   string `json:"name"`
		Status string `json:"status"`
	} `json:"stappen"`
	Fout struct {
		Code         string `json:"code"`
		VolgendeStap string `json:"volgende_stap"`
	} `json:"fout"`
}

func decodeDoc(t *testing.T, out string) automationDoc {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(out))
	var doc automationDoc
	if err := dec.Decode(&doc); err != nil {
		t.Fatalf("geen JSON: %v\n%s", err, out)
	}
	if dec.More() {
		t.Fatalf("meer dan één JSON-document:\n%s", out)
	}
	return doc
}

func noHostFile(t *testing.T, dir string) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(dir, "fake-host.json")); err == nil {
		t.Error("er is toch iets geïnstalleerd")
	}
}

func TestAutomationYesWithDevNullRunsTwiceAndSecondRunIsAlreadyDone(t *testing.T) {
	t.Setenv("FOSYX_ADMIN_PASSWORD", "pw-automatisering-1")
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	args := []string{"--adapter", "fake", "--json", "install", "--config", path, "--yes"}
	code, out, errs := execIn(t, env, devNull(t), args...)
	doc := decodeDoc(t, out)
	if code != 0 || errs != "" || doc.Status != "ok" || doc.URL == "" || len(doc.Stappen) == 0 {
		t.Fatalf("code %d, stderr %q, doc %+v", code, errs, doc)
	}
	for _, s := range doc.Stappen {
		if s.Status != "done" {
			t.Errorf("stap %s: %s", s.Name, s.Status)
		}
	}
	code, out, errs = execIn(t, env, devNull(t), args...)
	doc = decodeDoc(t, out)
	if code != 0 || errs != "" || doc.Status != "ok" {
		t.Fatalf("tweede run: code %d, stderr %q", code, errs)
	}
	for _, s := range doc.Stappen {
		if s.Status != "already_done" {
			t.Errorf("tweede run, stap %s: %s", s.Name, s.Status)
		}
	}
}

func TestAutomationJSONFailureIsOneDocumentAndStderrIsEmpty(t *testing.T) {
	t.Setenv("FOSYX_ADMIN_PASSWORD", "pw-automatisering-2")
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	code, out, errs := execIn(t, env, devNull(t), "--adapter", "fake", "--scenario", "database-faalt", "--json", "install", "--config", path, "--yes")
	doc := decodeDoc(t, out)
	if code != 1 || errs != "" {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	if doc.Status != "failed" || doc.FailedStep == "" || doc.Fout.Code == "" || doc.Fout.VolgendeStap == "" {
		t.Errorf("onvolledig document: %+v", doc)
	}
}

func TestAutomationFailureWithoutJSONIsOnlyOneMessageOnStderr(t *testing.T) {
	t.Setenv("FOSYX_ADMIN_PASSWORD", "pw-automatisering-3")
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	code, out, errs := execIn(t, env, devNull(t), "--adapter", "fake", "--scenario", "database-faalt", "install", "--config", path, "--yes")
	if code != 1 || out != "" || strings.Count(errs, `stap "database"`) != 1 || !strings.Contains(errs, "Wat nu:") {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errs)
	}
	if strings.Contains(errs, "pw-automatisering-3") {
		t.Error("wachtwoord in uitvoer")
	}
}

func TestAutomationUnknownFlagOrAdapterIsExit2AndInstallsNothing(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	for _, args := range [][]string{
		{"--adapter", "fake", "install", "--bogus"},
		{"--adapter", "fake", "install", "--config", path, "--yes", "--bogus"},
		{"--adapter", "fake", "--json", "install", "--config", path, "--yes", "--bogus"},
		{"--adapter", "onbekend", "install", "--config", path, "--yes"},
		{"--adapter", "fake", "install", "--config", "/bestaat/niet.json", "--bogus"},
	} {
		env, dir := installEnv(t)
		code, out, errs := execIn(t, env, devNull(t), args...)
		if code != 2 || out != "" || errs == "" {
			t.Errorf("%v: code %d, stdout %q, stderr %q", args, code, out, errs)
		}
		noHostFile(t, dir)
		if _, err := os.Stat(filepath.Join(dir, "app.db")); err == nil {
			t.Errorf("%v: database hoort niet aangemaakt te zijn", args)
		}
	}
}

func TestAutomationWithoutConfirmationAndWithoutTerminalIsExit2(t *testing.T) {
	t.Setenv("FOSYX_ADMIN_PASSWORD", "pw-automatisering-4")
	path := writeInstallFile(t, "install.json", installJSON)
	pr, pw, err := os.Pipe() // schrijfkant blijft open: lezen zou blijven hangen
	if err != nil {
		t.Fatal(err)
	}
	defer pr.Close()
	defer pw.Close()
	empty, err := os.CreateTemp(t.TempDir(), "leeg")
	if err != nil {
		t.Fatal(err)
	}
	defer empty.Close()
	for name, stdin := range map[string]io.Reader{"pipe": pr, "leeg bestand": empty, "/dev/null": devNull(t)} {
		env, dir := installEnv(t)
		code, out, errs := execIn(t, env, stdin, "--adapter", "fake", "install", "--config", path)
		if code != 2 || out != "" || !strings.Contains(errs, "--yes") || !strings.Contains(errs, "--non-interactive") {
			t.Errorf("%s: code %d, stdout %q, stderr %q", name, code, out, errs)
		}
		noHostFile(t, dir)
	}
}

// Rechtgezet: ontbrekende verbindingsgegevens voor --adapter real zijn verkeerd gebruik (exitcode 2, zie install_real_usage_test.go), geen installatiefout (1); met --json staat het ene document op stdout en is stderr leeg.
func TestAutomationRealAdapterWithYesNeverAsksAndExits2(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	code, out, errs := execIn(t, env, devNull(t), "--adapter", "real", "--json", "install", "--config", path, "--yes")
	if code != 2 || errs != "" {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errs)
	}
	doc := decodeDoc(t, out)
	if doc.Status != "usage_error" {
		t.Errorf("document: %+v", doc)
	}
}
