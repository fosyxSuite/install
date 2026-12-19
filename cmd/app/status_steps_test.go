package main

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"
)

// Rechtgezet: een installatie heeft vijf stappen (create-container, start-container, database, core, register-host); bij een mislukte database-stap zijn core en register-host overgeslagen.

// stepText geeft de statustekst (eerste kolom na de naam, zonder tijd) van stapnaam name
// in de uitvoer van `app status`.
func stepText(out, name string) string {
	for _, line := range strings.Split(out, "\n") {
		if t := strings.TrimSpace(line); strings.HasPrefix(t, name+" ") {
			rest := strings.TrimSpace(strings.TrimPrefix(t, name))
			return strings.SplitN(rest, "  ", 2)[0]
		}
	}
	return ""
}

// statusJSON is de uitvoer van `app status --json`.
type statusJSON struct {
	Installaties []struct {
		Stappen []struct {
			Naam, Status string
			StatusTekst  string  `json:"status_tekst"`
			Started      *string `json:"started"`
			Finished     *string `json:"finished"`
		} `json:"stappen"`
	} `json:"installaties"`
}

// Een eigen scenario zonder terugdraaien: geslaagde stappen blijven 'voltooid'.
func TestStatusAfterDatabaseFailureWithoutRollbackShowsCompletedAndFailedSteps(t *testing.T) {
	sc := writeInstallFile(t, "sc.json", `{"fail":{"database":"stuk"}}`)
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	if code, _, _ := exec(t, env, "--adapter", "fake", "--scenario", sc, "install", "--config", path, "--yes"); code != 1 {
		t.Fatalf("install: code %d", code)
	}
	code, out, errs := exec(t, env, "status")
	if code != 0 || errs != "" || !strings.HasPrefix(out, "1 installatie\n") {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errs)
	}
	if got := stepText(out, "create-container"); got != "voltooid" {
		t.Errorf("create-container: %q\n%s", got, out)
	}
	if got := stepText(out, "database"); got != "mislukt" {
		t.Errorf("database: %q\n%s", got, out)
	}
}

func TestStatusAfterBuiltinDatabaseFailureShowsRolledBackSteps(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	code, _, errs := exec(t, env, "--adapter", "fake", "--scenario", "database-faalt", "install", "--config", path, "--yes")
	if code != 1 || !strings.Contains(errs, "database") {
		t.Fatalf("install: code %d, stderr %q", code, errs)
	}
	code, out, errs := exec(t, env, "status")
	if code != 0 || errs != "" || !strings.HasPrefix(out, "1 installatie\n") {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errs)
	}
	for _, name := range []string{"create-container", "start-container"} {
		if got := stepText(out, name); got != "teruggedraaid" {
			t.Errorf("%s: %q\n%s", name, got, out)
		}
	}
	if got := stepText(out, "database"); got != "mislukt" {
		t.Errorf("database: %q\n%s", got, out)
	}
	for _, bad := range []string{"voltooid", "terugdraaien mislukt"} {
		if strings.Contains(out, bad) {
			t.Errorf("geen stap hoort %q te zijn:\n%s", bad, out)
		}
	}

	_, js, _ := exec(t, env, "status", "--json")
	var got statusJSON
	if err := json.Unmarshal([]byte(js), &got); err != nil || len(got.Installaties) != 1 {
		t.Fatalf("json %q: %v", js, err)
	}
	if strings.Contains(js, `"aantal"`) {
		t.Errorf("aantal hoort niet top-level: %s", js)
	}
	for _, s := range got.Installaties[0].Stappen {
		switch s.Naam {
		case "database":
			if s.Status != "failed" || s.StatusTekst != "mislukt" {
				t.Errorf("database: %+v", s)
			}
		case "create-container", "start-container":
			if s.Status != "rolled_back" || s.StatusTekst != "teruggedraaid" {
				t.Errorf("%s: %+v", s.Naam, s)
			}
		}
	}
}

func TestStatusShowsStatusAndTimePerStepAfterInstall(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	if code, _, _ := exec(t, env, "--adapter", "fake", "install", "--config", path, "--yes"); code != 0 {
		t.Fatalf("install: code %d", code)
	}
	code, out, errs := exec(t, env, "status")
	if code != 0 || errs != "" {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	re := regexp.MustCompile(`(?m)^  create-container +voltooid +\d{4}-\d\d-\d\d \d\d:\d\d:\d\d$`)
	if !re.MatchString(out) {
		t.Errorf("geen status met tijd voor create-container:\n%s", out)
	}
	if got := stepText(out, "database"); got != "voltooid" {
		t.Errorf("database: %q\n%s", got, out)
	}
}

func TestStatusShowsRolledBackSteps(t *testing.T) {
	sc := writeInstallFile(t, "sc.json", `{"fail":{"database":"stuk"},"rollback_on_failure":true}`)
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	if code, _, _ := exec(t, env, "--adapter", "fake", "--scenario", sc, "install", "--config", path, "--yes"); code != 1 {
		t.Fatalf("install: code %d", code)
	}
	code, out, errs := exec(t, env, "status")
	if code != 0 || errs != "" {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	for _, name := range []string{"create-container", "start-container"} {
		if got := stepText(out, name); got != "teruggedraaid" {
			t.Errorf("%s: %q\n%s", name, got, out)
		}
	}
	if got := stepText(out, "database"); got != "mislukt" {
		t.Errorf("database: %q\n%s", got, out)
	}
}

func TestStatusShowsRollbackFailure(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	if code, _, _ := exec(t, env, "--adapter", "fake", "--scenario", "terugdraaien-faalt", "install", "--config", path, "--yes"); code != 1 {
		t.Fatalf("install: code %d", code)
	}
	_, out, _ := exec(t, env, "status")
	if got := stepText(out, "create-container"); got != "terugdraaien mislukt" {
		t.Errorf("create-container: %q\n%s", got, out)
	}
	if got := stepText(out, "start-container"); got != "teruggedraaid" {
		t.Errorf("start-container: %q\n%s", got, out)
	}
}

// Rechtgezet: vijf stappen (register-host erbij) in plaats van vier.
func TestStatusJSONHasStatusAndTimesPerStep(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	exec(t, env, "--adapter", "fake", "--scenario", "terugdraaien-faalt", "install", "--config", path, "--yes")
	code, out, errs := exec(t, env, "status", "--json")
	if code != 0 || errs != "" {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	var got statusJSON
	if err := json.Unmarshal([]byte(out), &got); err != nil || len(got.Installaties) != 1 || len(got.Installaties[0].Stappen) != 5 {
		t.Fatalf("uitvoer %q, fout %v", out, err)
	}
	stappen := got.Installaties[0].Stappen
	if stappen[4].Naam != "register-host" || stappen[4].Status != "skipped" {
		t.Errorf("laatste stap: %+v", stappen[4])
	}
	for _, s := range stappen {
		if s.Naam == "start-container" && (s.Status != "rolled_back" || s.StatusTekst != "teruggedraaid") {
			t.Errorf("start-container: %+v", s)
		}
		if s.Status == "" {
			t.Errorf("stap %s zonder status", s.Naam)
		}
		if s.Started == nil || s.Finished == nil {
			t.Errorf("stap %s mist started of finished: %+v", s.Naam, s)
		}
	}
	if s := stappen[0]; s.Started == nil || !strings.Contains(*s.Started, "T") {
		t.Errorf("eerste stap heeft geen RFC3339-starttijd: %+v", s)
	}
}

func TestStatusWithoutInstallationsStillShowsCountZero(t *testing.T) {
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "status")
	if code != 0 || errs != "" || out != "geen installaties\n" {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errs)
	}
	code, out, errs = exec(t, env, "status", "--json")
	if code != 0 || errs != "" || strings.TrimSpace(out) != `{"installaties":[]}` {
		t.Fatalf("json: code %d, stdout %q, stderr %q", code, out, errs)
	}
}

func TestStatusTwoDataDirsShareNothing(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	envA, _ := installEnv(t)
	envB, _ := installEnv(t)
	if code, _, _ := exec(t, envA, "--adapter", "fake", "install", "--config", path, "--yes"); code != 0 {
		t.Fatalf("install: code %d", code)
	}
	if _, out, _ := exec(t, envB, "status"); out != "geen installaties\n" {
		t.Errorf("tweede datamap deelt gegevens: %q", out)
	}
}
