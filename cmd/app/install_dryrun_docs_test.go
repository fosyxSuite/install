package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

const exampleFile = "../../features/cli/examples/install-dryrun.json"

func TestExampleFileRunsEveryScenario(t *testing.T) {
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "install", "--dry-run", "--config", exampleFile)
	if code != 0 || errs != "" || !strings.Contains(out, "naam=fosyx-core") {
		t.Fatalf("zonder --name: %d %q\n%s", code, errs, out)
	}
	code, out, errs = exec(t, env, "--adapter", "fake", "install", "--dry-run", "--config", exampleFile, "--name", "andere-naam")
	if code != 0 || errs != "" || !strings.Contains(out, "naam=andere-naam") || strings.Contains(out, "fosyx-core") {
		t.Errorf("--name tekst: %d %q\n%s", code, errs, out)
	}
	code, out, _ = exec(t, env, "--adapter", "fake", "--json", "install", "--dry-run", "--config", exampleFile, "--name", "andere-naam")
	if code != 0 || !strings.Contains(out, `"naam":"andere-naam"`) || strings.Contains(out, "fosyx-core") {
		t.Errorf("--name json: %d\n%s", code, out)
	}
}

func TestDryRunMemoryErrorTextAndJSONChangeNothing(t *testing.T) {
	env, _ := installEnv(t)
	t.Setenv("APP_FAKE_MEMORY_MB", "2048")
	code, out, errs := exec(t, env, "--adapter", "fake", "install", "--dry-run", "--config", exampleFile)
	if code != 1 || errs == "" || !strings.Contains(out, "geheugen") || !strings.Contains(out, "fout") || !strings.Contains(out, "1. Container aanmaken") {
		t.Fatalf("tekst: %d %q\n%s", code, errs, out)
	}
	code, out, _ = exec(t, env, "--adapter", "fake", "--json", "install", "--dry-run", "--config", exampleFile)
	var rep struct {
		Preflight []struct {
			Naam     string `json:"naam"`
			Uitkomst string `json:"uitkomst"`
		} `json:"preflight"`
	}
	if err := json.Unmarshal([]byte(out), &rep); code != 1 || err != nil {
		t.Fatalf("json: %d %v\n%s", code, err, out)
	}
	found := false
	for _, p := range rep.Preflight {
		if p.Naam == "geheugen" && p.Uitkomst == "fout" {
			found = true
		}
	}
	if !found {
		t.Errorf("geheugen/fout ontbreekt: %s", out)
	}
	exec(t, env, "--adapter", "fake", "install", "--dry-run", "--config", "/bestaat/niet.json")
	if c, o, _ := exec(t, env, "--json", "status"); c != 0 || strings.TrimSpace(o) != `{"installaties":[]}` {
		t.Errorf("database gewijzigd: %d %q", c, o)
	}
}

func TestHelpDocumentsFakeEnvVariables(t *testing.T) {
	env, _ := installEnv(t)
	for _, args := range [][]string{{"help"}, {"install", "--help"}} {
		code, out, _ := exec(t, env, args...)
		if code != 0 {
			t.Fatalf("%v: code %d", args, code)
		}
		for _, want := range []string{"APP_FAKE_MEMORY_MB", "APP_FAKE_CLOCKDIFF", "--adapter fake", "APP_FAKE_MEMORY_MB=2048 app --adapter fake install --dry-run"} {
			if !strings.Contains(out, want) {
				t.Errorf("%v: mist %q", args, want)
			}
		}
	}
}

func TestExampleFileExists(t *testing.T) {
	if _, err := os.Stat(exampleFile); err != nil {
		t.Fatal(err)
	}
}
