package main

import (
	"encoding/json"
	"strings"
	"testing"
)

type jsonFout struct {
	Stap         string `json:"stap"`
	Oorzaak      string `json:"oorzaak"`
	VolgendeStap string `json:"volgende_stap"`
}

type jsonWaarschuwing struct {
	Acties []string `json:"acties"`
}

func decodeInstallJSON(t *testing.T, out string) (map[string]json.RawMessage, *jsonFout, *jsonWaarschuwing) {
	t.Helper()
	var raw map[string]json.RawMessage
	if err := json.Unmarshal([]byte(out), &raw); err != nil {
		t.Fatalf("stdout is geen JSON-object: %v\n%s", err, out)
	}
	var fout *jsonFout
	var warn *jsonWaarschuwing
	if v, ok := raw["fout"]; ok {
		if err := json.Unmarshal(v, &fout); err != nil {
			t.Fatal(err)
		}
	}
	if v, ok := raw["terugdraai_waarschuwing"]; ok {
		if err := json.Unmarshal(v, &warn); err != nil {
			t.Fatal(err)
		}
	}
	return raw, fout, warn
}

func TestInstallJSONRollbackFailureHasFoutAndSeparateWarning(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	for _, name := range []string{"terugdraaien-faalt", "rollback-faalt"} {
		env, _ := installEnv(t)
		env["FOSYX_ADMIN_PASSWORD"] = "S3cretWachtwoord!"
		code, out, _ := exec(t, env, "--adapter", "fake", "--scenario", name, "--json", "install", "--config", path, "--yes")
		if code != 1 {
			t.Fatalf("%s: code %d", name, code)
		}
		_, fout, warn := decodeInstallJSON(t, out)
		if fout == nil || fout.Stap != "database" || fout.Oorzaak != "database kon niet worden ingericht" || fout.VolgendeStap == "" {
			t.Fatalf("%s: fout = %+v", name, fout)
		}
		if warn == nil || len(warn.Acties) == 0 || !strings.Contains(warn.Acties[0], "verwijder container 100 handmatig") {
			t.Fatalf("%s: waarschuwing = %+v", name, warn)
		}
		if strings.Contains(out, "S3cretWachtwoord!") {
			t.Errorf("%s: geheim in uitvoer:\n%s", name, out)
		}
	}
}

func TestInstallJSONDatabaseFailureHasNoRollbackWarning(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	code, out, _ := exec(t, env, "--adapter", "fake", "--scenario", "database-faalt", "--json", "install", "--config", path, "--yes")
	if code != 1 {
		t.Fatalf("code %d", code)
	}
	raw, fout, _ := decodeInstallJSON(t, out)
	if fout == nil || fout.Stap != "database" {
		t.Fatalf("fout = %+v", fout)
	}
	if v, ok := raw["terugdraai_waarschuwing"]; ok && string(v) != "null" {
		t.Errorf("terugdraai_waarschuwing hoort afwezig te zijn: %s", v)
	}
}

func TestInstallJSONSuccessHasNoFoutFields(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "--json", "install", "--config", path, "--yes")
	if code != 0 || errs != "" {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	raw, _, _ := decodeInstallJSON(t, out)
	if _, ok := raw["fout"]; ok {
		t.Errorf("fout hoort afwezig te zijn:\n%s", out)
	}
	if _, ok := raw["terugdraai_waarschuwing"]; ok {
		t.Errorf("terugdraai_waarschuwing hoort afwezig te zijn:\n%s", out)
	}
}
