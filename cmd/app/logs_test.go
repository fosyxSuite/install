package main

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"
)

func TestLogsAfterInstallShowsTimeAndStepPerLine(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	if code, _, _ := exec(t, env, "--adapter", "fake", "install", "--config", path, "--yes"); code != 0 {
		t.Fatalf("install: code %d", code)
	}
	code, out, errs := exec(t, env, "logs")
	if code != 0 || errs != "" {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	re := regexp.MustCompile(`(?m)^\d{4}-\d\d-\d\d \d\d:\d\d:\d\d  info +create-container +gelukt$`)
	if !re.MatchString(out) {
		t.Errorf("geen logregel met tijd en stap:\n%s", out)
	}
}

func TestLogsAfterFailedStepShowsErrorLine(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	if code, _, _ := exec(t, env, "--adapter", "fake", "--scenario", "database-faalt", "install", "--config", path, "--yes"); code != 1 {
		t.Fatalf("install: code %d", code)
	}
	code, out, _ := exec(t, env, "logs")
	if code != 0 || !strings.Contains(out, "error") || !strings.Contains(out, "database") {
		t.Errorf("code %d:\n%s", code, out)
	}
}

func TestLogsJSONHasTimeLevelStepMessage(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	exec(t, env, "--adapter", "fake", "install", "--config", path, "--yes")
	code, out, _ := exec(t, env, "logs", "--json")
	var items []map[string]string
	if code != 0 || json.Unmarshal([]byte(out), &items) != nil || len(items) == 0 {
		t.Fatalf("code %d, uitvoer %q", code, out)
	}
	for _, k := range []string{"time", "level", "step", "message"} {
		if items[0][k] == "" {
			t.Errorf("veld %s leeg: %v", k, items[0])
		}
	}
}

func TestLogsWithoutLogShowsNoneFound(t *testing.T) {
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "logs")
	if code != 0 || errs != "" || strings.TrimSpace(out) != "Geen logboek gevonden." {
		t.Errorf("code %d, stdout %q, stderr %q", code, out, errs)
	}
}

func TestHelpListsLogs(t *testing.T) {
	code, out, _ := exec(t, nil, "help")
	if code != 0 || !regexp.MustCompile(`(?m)^  logs +`).MatchString(out) {
		t.Errorf("code %d:\n%s", code, out)
	}
}
