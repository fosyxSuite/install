package main

import (
	"encoding/json"
	"strings"
	"testing"
)

type updateJSON struct {
	Current string   `json:"current"`
	Latest  string   `json:"latest"`
	Steps   []string `json:"steps"`
	From    string   `json:"from"`
	To      string   `json:"to"`
	Status  string   `json:"status"`
	Healthy bool     `json:"healthy"`
	Error   string   `json:"error"`
}

func TestUpdateDryRunShowsVersionsAndSteps(t *testing.T) {
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "update", "--dry-run")
	if code != 0 || errs != "" {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	for _, want := range []string{"1.0.0", "1.1.0", "1.", "2.", "3."} {
		if !strings.Contains(out, want) {
			t.Errorf("mist %q in:\n%s", want, out)
		}
	}
}

func TestUpdateDryRunJSONHasPlan(t *testing.T) {
	env, _ := installEnv(t)
	code, out, _ := exec(t, env, "--adapter", "fake", "--json", "update", "--dry-run")
	var d updateJSON
	if code != 0 || json.Unmarshal([]byte(out), &d) != nil {
		t.Fatalf("code %d, %s", code, out)
	}
	if d.Current != "1.0.0" || d.Latest != "1.1.0" || len(d.Steps) != 3 {
		t.Errorf("plan %+v", d)
	}
}

func TestUpdateYesUpdatesAndIsHealthy(t *testing.T) {
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "update", "--yes")
	if code != 0 || errs != "" || !strings.Contains(out, "1.1.0") || !strings.Contains(out, "gezond") {
		t.Fatalf("code %d, out %q, err %q", code, out, errs)
	}
	code, out, _ = exec(t, env, "--adapter", "fake", "--json", "update", "--yes")
	var d updateJSON
	if code != 0 || json.Unmarshal([]byte(out), &d) != nil || d.Status != "updated" || !d.Healthy {
		t.Errorf("code %d, %s", code, out)
	}
}

func TestUpdateHealthFailureRollsBackWithCauseAndExit1(t *testing.T) {
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "--scenario", "health-faalt", "update", "--yes")
	if code != 1 || !strings.Contains(errs, "gezondheidscontrole") || !strings.Contains(out, "1.0.0") {
		t.Fatalf("code %d, out %q, err %q", code, out, errs)
	}
	code, out, errs = exec(t, env, "--adapter", "fake", "--scenario", "health-faalt", "--json", "update", "--yes")
	var d updateJSON
	if code != 1 || errs != "" || json.Unmarshal([]byte(out), &d) != nil || d.Status != "rolled_back" || d.Healthy || d.Error == "" {
		t.Errorf("code %d, %s, err %q", code, out, errs)
	}
}

func TestUpdateWithoutYesOrDryRunIsUsageError(t *testing.T) {
	env, _ := installEnv(t)
	if code, _, errs := exec(t, env, "--adapter", "fake", "update"); code != 2 || errs == "" {
		t.Errorf("code %d, err %q", code, errs)
	}
	if code, _, _ := exec(t, env, "--adapter", "fake", "update", "--bogus"); code != 2 {
		t.Errorf("onbekende vlag: code %d", code)
	}
}

func TestUpdateRealAdapterIsReadableError(t *testing.T) {
	env, _ := installEnv(t)
	code, _, errs := exec(t, env, "--adapter", "real", "update", "--yes")
	if code != 1 || !strings.Contains(errs, "nephost") {
		t.Errorf("code %d, err %q", code, errs)
	}
}

func TestHelpListsUpdate(t *testing.T) {
	env, _ := installEnv(t)
	_, out, _ := exec(t, env, "help")
	if !strings.Contains(out, "update") {
		t.Errorf("help mist update:\n%s", out)
	}
}
