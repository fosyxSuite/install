package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var coreDSNPattern = regexp.MustCompile(`^postgres://fosyx:([^@]+)@(\d+\.\d+\.\d+\.\d+):5432/fosyx$`)

func readCoreEnvDSN(t *testing.T, dir string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, "fake-core-env.json"))
	if err != nil {
		t.Fatalf("fake-core-env.json: %v", err)
	}
	var env struct{ DBDSN string }
	if err := json.Unmarshal(data, &env); err != nil {
		t.Fatal(err)
	}
	return env.DBDSN
}

func TestCoreDBInstallMakesTwoContainersAndDSNAndHidesPassword(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, dir := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "--json", "install", "--config", path, "--yes")
	if code != 0 {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	var res struct {
		HostRegistered bool `json:"host_registered"`
		Steps          []struct{ Name, Status string }
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("json: %v\n%s", err, out)
	}
	names := []string{}
	for _, s := range res.Steps {
		names = append(names, s.Name)
	}
	if got := strings.Join(names, ","); !strings.HasPrefix(got, "create-container,start-container,database,core") || !res.HostRegistered {
		t.Errorf("stappen %q, host_registered %v", got, res.HostRegistered)
	}
	containers := hostContainers(t, dir)
	if _, ok := containers["core-db"]; len(containers) != 2 || !ok {
		t.Errorf("containers: %+v", containers)
	}
	m := coreDSNPattern.FindStringSubmatch(readCoreEnvDSN(t, dir))
	if m == nil {
		t.Fatalf("DB_DSN klopt niet: %q", readCoreEnvDSN(t, dir))
	}
	_, logs, _ := exec(t, env, "logs")
	for _, text := range []string{out, errs, logs} {
		if strings.Contains(text, m[1]) {
			t.Errorf("wachtwoord in uitvoer of logboek")
		}
	}
}

func TestCoreDBSecondRunKeepsContainerAndPassword(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, dir := installEnv(t)
	if code, _, errs := exec(t, env, "--adapter", "fake", "install", "--config", path, "--yes"); code != 0 {
		t.Fatalf("eerste run: %d %q", code, errs)
	}
	first := readCoreEnvDSN(t, dir)
	code, out, errs := exec(t, env, "--adapter", "fake", "install", "--config", path, "--yes")
	if code != 0 || !strings.Contains(out, "overgeslagen (al klaar)") {
		t.Fatalf("tweede run: %d %q\n%s", code, errs, out)
	}
	if len(hostContainers(t, dir)) != 2 || readCoreEnvDSN(t, dir) != first {
		t.Errorf("tweede run wijzigde iets: %+v", hostContainers(t, dir))
	}
}

func TestCoreDBHealthFailureRemovesCoreDB(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, dir := installEnv(t)
	code, _, errs := exec(t, env, "--adapter", "fake", "--scenario", "health-faalt", "install", "--config", path, "--yes")
	if code != 1 {
		t.Fatalf("code %d, %q", code, errs)
	}
	if c := hostContainers(t, dir); len(c) != 0 {
		t.Errorf("containers na terugdraaien: %+v", c)
	}
}

func TestCoreDBDatabaseFailureLeavesNothingAndHasPlainError(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, dir := installEnv(t)
	code, _, errs := exec(t, env, "--adapter", "fake", "--scenario", "database-faalt", "install", "--config", path, "--yes")
	if code != 1 || !strings.Contains(errs, "Oorzaak: database kon niet worden ingericht") ||
		strings.Contains(errs, "step failed") || strings.Contains(errs, "core-db mislukt") {
		t.Fatalf("code %d, stderr:\n%s", code, errs)
	}
	if c := hostContainers(t, dir); len(c) != 0 {
		t.Errorf("containers: %+v", c)
	}
}

func TestCoreDBNeverReadyIsRolledBack(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, dir := installEnv(t)
	env["APP_COREDB_TIMEOUT"] = "50ms"
	if code, _, errs := exec(t, env, "--adapter", "fake", "--scenario", "dbm-nooit-klaar", "install", "--config", path, "--yes"); code != 1 {
		t.Fatalf("code %d, %q", code, errs)
	}
	_, out, _ := exec(t, env, "status")
	if got := stepText(out, "database"); got != "teruggedraaid" {
		t.Errorf("database: %q\n%s", got, out)
	}
	if _, ok := hostContainers(t, dir)["core-db"]; ok {
		t.Errorf("core-db staat nog op de nephost")
	}
}
