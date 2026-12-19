package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const installJSON = `{"host":"pve.lan","storage":"local-lvm","bridge":"vmbr0","dhcp":true,"name":"fosyx","domain":"example.org","admin":{"username":"beheerder","password_ref":"env:FOSYX_ADMIN_PASSWORD"}}`

func writeInstallFile(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// installEnv geeft een eigen, lege datamap: installaties bewaren hun toestand daar.
func installEnv(t *testing.T) (map[string]string, string) {
	t.Helper()
	dir := t.TempDir()
	return map[string]string{"DATA_DIR": dir}, dir
}

func TestInstallDatabaseFailureExplainsStepCauseAndNextStep(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	for _, args := range [][]string{
		{"--adapter", "fake", "--scenario", "database-faalt", "install", "--config", path, "--yes"},
		{"--scenario", "database-faalt", "install", "--config", path, "--yes"},
		{"install", "--config", path, "--yes", "--adapter", "fake", "--scenario", "database-faalt"},
	} {
		code, out, errs := exec(t, env, args...)
		if code != 1 || out != "" {
			t.Fatalf("%v: code %d, stdout %q", args, code, out)
		}
		for _, want := range []string{`stap "database"`, "Oorzaak: database kon niet worden ingericht", "Wat nu:", "--yes", "blijft staan"} {
			if !strings.Contains(errs, want) {
				t.Errorf("%v: mist %q in:\n%s", args, want, errs)
			}
		}
		lower := strings.ToLower(errs)
		for _, banned := range []string{"waarschuwing", "handmatig", "terugdraai"} {
			if strings.Contains(lower, banned) {
				t.Errorf("%v: onverwacht %q in:\n%s", args, banned, errs)
			}
		}
		if strings.Contains(strings.TrimRight(errs, "\n"), "\n\n") {
			t.Errorf("%v: geen lege regel verwacht (geen aparte waarschuwing):\n%s", args, errs)
		}
	}
}

func TestRollbackFailureShowsErrorThenSeparateWarning(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	for _, name := range []string{"terugdraaien-faalt", "rollback-faalt"} {
		env, _ := installEnv(t)
		code, out, errs := exec(t, env, "--adapter", "fake", "--scenario", name, "install", "--config", path, "--yes")
		if code != 1 || out != "" {
			t.Fatalf("%s: code %d, stdout %q, stderr %q", name, code, out, errs)
		}
		errPart, warnPart, found := strings.Cut(errs, "\n\n")
		if !found {
			t.Fatalf("%s: waarschuwing staat niet los van de foutmelding:\n%s", name, errs)
		}
		for _, want := range []string{`stap "database"`, "Oorzaak: database kon niet worden ingericht", "Wat nu:"} {
			if !strings.Contains(errPart, want) {
				t.Errorf("%s: foutmelding mist %q:\n%s", name, want, errPart)
			}
		}
		if strings.Contains(strings.ToLower(errPart), "waarschuwing") {
			t.Errorf("%s: waarschuwing hoort niet in de foutmelding:\n%s", name, errPart)
		}
		if !strings.HasPrefix(warnPart, "Waarschuwing: terugdraaien mislukt") {
			t.Errorf("%s: eigen kop ontbreekt:\n%s", name, warnPart)
		}
		for _, want := range []string{"verwijder container 100 handmatig", "fosyx", "pct destroy 100", "Reden: container kon niet worden verwijderd"} {
			if !strings.Contains(warnPart, want) {
				t.Errorf("%s: waarschuwing mist %q:\n%s", name, want, warnPart)
			}
		}
		if strings.Contains(errs, "step failed") {
			t.Errorf("%s: technisch voorvoegsel in uitvoer:\n%s", name, errs)
		}
	}
}

// De container blijft op de nephost staan (verwijderen faalde) onder de sleutel
// "containers", op naam; de volgende run herstelt hem.
func TestRollbackFailureLeavesContainerAndNextRunRepairsIt(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, dir := installEnv(t)
	if code, _, _ := exec(t, env, "--adapter", "fake", "--scenario", "terugdraaien-faalt", "install", "--config", path, "--yes"); code != 1 {
		t.Fatalf("eerste run: code %d", code)
	}
	data, err := os.ReadFile(filepath.Join(dir, "fake-host.json"))
	if _, ok := hostContainers(t, dir)["fosyx"]; err != nil || !strings.Contains(string(data), `"containers"`) || !ok {
		t.Fatalf("container fosyx hoort nog te bestaan onder containers: %q, %v", data, err)
	}
	code, out, errs := exec(t, env, "--adapter", "fake", "install")
	if code != 0 || errs != "" || !strings.Contains(out, "container fosyx.") {
		t.Errorf("hervatten: code %d, stdout %q, stderr %q", code, out, errs)
	}
	if got := hostContainers(t, dir)["fosyx"]; got.Status != "running" {
		t.Errorf("na herstel hoort fosyx te draaien: %+v", got)
	}
}

func TestInvalidScenarioNamesRollbackScenarios(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "--scenario", "bestaat-niet", "install", "--config", path, "--yes")
	if code != 2 || out != "" {
		t.Fatalf("code %d, stdout %q", code, out)
	}
	for _, want := range []string{"terugdraaien-faalt", "rollback-faalt"} {
		if !strings.Contains(errs, want) {
			t.Errorf("mist %q in:\n%s", want, errs)
		}
	}
}

func TestRestartCleanupFailureShowsSeparateWarning(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	if code, _, errs := exec(t, env, "--adapter", "fake", "install", "--config", path, "--yes"); code != 0 {
		t.Fatalf("eerste installatie: code %d, stderr %q", code, errs)
	}
	scenario := writeInstallFile(t, "scenario.json", `{"fail":{"delete":"verwijderen geweigerd"}}`)
	code, out, errs := exec(t, env, "--adapter", "fake", "--scenario", scenario, "install", "--restart", "--yes")
	if code != 1 || out != "" {
		t.Fatalf("code %d, stdout %q", code, out)
	}
	errPart, warnPart, found := strings.Cut(errs, "\n\n")
	if !found {
		t.Fatalf("waarschuwing staat niet los van de foutmelding:\n%s", errs)
	}
	if strings.Contains(errPart, "Waarschuwing") {
		t.Errorf("waarschuwing hoort niet in de foutmelding:\n%s", errPart)
	}
	for _, want := range []string{"Waarschuwing", "container 100", "fosyx", "pct destroy 100", "verwijderen geweigerd"} {
		if !strings.Contains(warnPart, want) {
			t.Errorf("waarschuwing mist %q:\n%s", want, warnPart)
		}
	}
}

// Een eerste installatie zonder --yes/--non-interactive en zonder echte terminal op stdin
// (go test geeft /dev/null) wordt geweigerd: exitcode 2, er wordt niets geïnstalleerd.
func TestInstallFirstRunWithoutConfirmationIsExit2AndInstallsNothing(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, dir := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "install", "--config", path)
	if code != 2 || out != "" || !strings.Contains(errs, "--yes") {
		t.Errorf("zonder --yes: code %d, stdout %q, stderr %q", code, out, errs)
	}
	if _, err := os.Stat(filepath.Join(dir, "fake-host.json")); err == nil {
		t.Error("er is toch iets geïnstalleerd")
	}
	fresh, _ := installEnv(t)
	code, out, errs = exec(t, fresh, "--adapter", "fake", "install", "--config", path, "--yes")
	if code != 0 || errs != "" || !strings.Contains(out, "container fosyx.") || strings.Contains(out, "container 100") {
		t.Errorf("met --yes: code %d, stdout %q, stderr %q", code, out, errs)
	}
	if !strings.Contains(out, "container aanmaken: aangemaakt") || strings.Contains(out, "container aanmaken: uitgevoerd") {
		t.Errorf("create-container hoort 'aangemaakt' te tonen:\n%s", out)
	}
}

// Zonder configuratie en zonder eerdere installatie is dat verkeerd gebruik (exitcode 2):
// de melding noemt de verplichte vlag --config en de vlaggen voor automatisering.
func TestInstallWithoutAnyHistoryNeedsAConfig(t *testing.T) {
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "install")
	if code != 2 || out != "" || !strings.Contains(errs, "--config PAD") || !strings.Contains(errs, "--non-interactive") {
		t.Errorf("code %d, stdout %q, stderr %q", code, out, errs)
	}
}

func TestInstallFailureHasNoSecrets(t *testing.T) {
	const password, token = "pw-uit-omgeving-123", "tok-geheim-456"
	t.Setenv("FOSYX_ADMIN_PASSWORD", password)
	path := writeInstallFile(t, "install.json", installJSON)
	scenario := writeInstallFile(t, "scenario.json",
		`{"fail":{"database":"inloggen met `+password+` en `+token+` mislukt","delete":"geweigerd met `+token+`"}}`)
	env, _ := installEnv(t)
	env["FOSYX_PVE_TOKEN"] = token

	// Zonder --json staat de gemaskeerde oorzaak op stderr; met --json in het document op stdout.
	for _, extra := range [][]string{nil, {"--json"}} {
		args := append([]string{"--adapter", "fake", "--scenario", scenario, "install", "--config", path, "--yes"}, extra...)
		code, out, errs := exec(t, env, args...)
		if code != 1 {
			t.Fatalf("%v: code %d", extra, code)
		}
		for _, stream := range []string{out, errs} {
			if strings.Contains(stream, password) || strings.Contains(stream, token) {
				t.Errorf("%v: geheim in uitvoer:\n%s", extra, stream)
			}
		}
		if !strings.Contains(out+errs, "***") {
			t.Errorf("%v: gemaskeerde oorzaak ontbreekt:\n%s\n%s", extra, out, errs)
		}
	}
}

// Rechtgezet: elke ronde krijgt een verse datamap; met één gedeelde datamap hervatte de tweede (--json) run de eerste, waardoor er niets terug te draaien was en de waarschuwing ontbrak.
func TestRollbackWarningHasNoSecrets(t *testing.T) {
	const password, token = "pw-uit-omgeving-123", "tok-geheim-456"
	t.Setenv("FOSYX_ADMIN_PASSWORD", password)
	path := writeInstallFile(t, "install.json", installJSON)
	scenario := writeInstallFile(t, "scenario.json",
		`{"rollback_on_failure":true,"fail":{"database":"inloggen met `+password+` mislukt","delete":"geweigerd met `+token+` en `+password+`"}}`)

	for _, extra := range [][]string{nil, {"--json"}} {
		env, _ := installEnv(t)
		env["FOSYX_PVE_TOKEN"] = token
		args := append([]string{"--adapter", "fake", "--scenario", scenario, "install", "--config", path, "--yes"}, extra...)
		code, out, errs := exec(t, env, args...)
		if code != 1 {
			t.Fatalf("%v: code %d", extra, code)
		}
		for _, stream := range []string{out, errs} {
			if strings.Contains(stream, password) || strings.Contains(stream, token) {
				t.Errorf("%v: geheim in uitvoer:\n%s", extra, stream)
			}
		}
		if extra == nil {
			if _, warn, found := strings.Cut(errs, "\n\n"); !found || !strings.Contains(warn, "Reden: geweigerd met ***") {
				t.Errorf("gemaskeerde waarschuwing ontbreekt:\n%s", errs)
			}
		} else if !strings.Contains(out, "geweigerd met ***") {
			t.Errorf("gemaskeerde waarschuwing ontbreekt in JSON:\n%s", out)
		}
	}
}

// Een installatie heeft vijf stappen; core en register-host zijn bij een mislukte database-stap overgeslagen (skipped). Het ingebouwde scenario database-faalt draait de geslaagde stappen succesvol terug.
// Met --json staat alles in het ene document op stdout; stderr blijft leeg.
func TestInstallJSONReportsFailureOnStdoutAndStderrIsEmpty(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "--scenario", "database-faalt", "--json", "install", "--config", path, "--yes")
	if code != 1 || errs != "" {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	var res struct {
		Steps []struct {
			Name   string `json:"name"`
			Status string `json:"status"`
		} `json:"steps"`
		FailedStep      string `json:"failed_step"`
		RolledBack      bool   `json:"rolled_back"`
		Error           string `json:"error"`
		RollbackWarning string `json:"rollback_warning"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("stdout is geen JSON: %v\n%s", err, out)
	}
	if res.FailedStep != "database" || !res.RolledBack || len(res.Steps) != 5 {
		t.Fatalf("resultaat = %+v", res)
	}
	if res.Steps[0].Status != "rolled_back" || res.Steps[1].Status != "rolled_back" || res.Steps[2].Status != "failed" ||
		res.Steps[3].Status != "skipped" || res.Steps[4].Status != "skipped" {
		t.Errorf("stappen = %+v", res.Steps)
	}
	if !strings.Contains(res.Error, "database kon niet worden ingericht") || res.RollbackWarning != "" {
		t.Errorf("error = %q, rollback_warning = %q", res.Error, res.RollbackWarning)
	}
}

func TestInstallJSONReportsErrorAndRollbackWarningAsSeparateFields(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "--scenario", "terugdraaien-faalt", "--json", "install", "--config", path, "--yes")
	if code != 1 || errs != "" {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	var res struct {
		Steps []struct {
			Name   string `json:"name"`
			Status string `json:"status"`
		} `json:"steps"`
		FailedStep      string `json:"failed_step"`
		RolledBack      bool   `json:"rolled_back"`
		Error           string `json:"error"`
		RollbackWarning string `json:"rollback_warning"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("stdout is geen JSON: %v\n%s", err, out)
	}
	if res.FailedStep != "database" || !res.RolledBack || len(res.Steps) != 5 {
		t.Fatalf("resultaat = %+v", res)
	}
	if res.Steps[0].Status != "rollback_failed" || res.Steps[1].Status != "rolled_back" || res.Steps[2].Status != "failed" ||
		res.Steps[3].Status != "skipped" || res.Steps[4].Status != "skipped" {
		t.Errorf("stappen = %+v", res.Steps)
	}
	if !strings.Contains(res.Error, "database kon niet worden ingericht") || strings.Contains(res.Error, "Waarschuwing") {
		t.Errorf("error = %q", res.Error)
	}
	for _, want := range []string{"Waarschuwing: terugdraaien mislukt", "verwijder container 100 handmatig"} {
		if !strings.Contains(res.RollbackWarning, want) {
			t.Errorf("rollback_warning mist %q: %q", want, res.RollbackWarning)
		}
	}
}

func TestInstallJSONSuccessHasNoErrorFields(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "--json", "install", "--config", path, "--yes")
	if code != 0 || errs != "" {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	if strings.Contains(out, `"error"`) || strings.Contains(out, "rollback_warning") {
		t.Errorf("onverwachte foutvelden in:\n%s", out)
	}
}
