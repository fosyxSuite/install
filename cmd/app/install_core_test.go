package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"fosyxinstaller/features/secrets"
)

type coreRunJSON struct {
	Steps []struct{ Name, Status string }
	Error string
}

func TestInstallHasFiveStepsWithRegisterHostLast(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "--json", "install", "--config", path, "--yes")
	if code != 0 {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	var res coreRunJSON
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("json: %v\n%s", err, out)
	}
	if len(res.Steps) != 5 || res.Steps[2].Name != "database" || res.Steps[3].Name != "core" || res.Steps[3].Status != "done" ||
		res.Steps[4].Name != "register-host" || res.Steps[4].Status != "done" {
		t.Fatalf("stappen: %+v", res.Steps)
	}
}

func TestInstallHealthFailsRollsBackWithExit1(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "--scenario", "health-faalt", "--json", "install", "--config", path, "--yes")
	if code != 1 {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	var res coreRunJSON
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("json: %v\n%s", err, out)
	}
	if len(res.Steps) != 5 || res.Steps[3].Status != "failed" && res.Steps[3].Status != "rolled_back" || res.Steps[4].Status != "skipped" {
		t.Fatalf("stappen: %+v", res.Steps)
	}
	if res.Steps[0].Status != "rolled_back" || !strings.Contains(res.Error, "gezondheidscontrole") {
		t.Errorf("stappen %+v, fout %q", res.Steps, res.Error)
	}
}

func TestInstallSecondRunSkipsAllFiveSteps(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	if code, _, errs := exec(t, env, "--adapter", "fake", "install", "--config", path, "--yes"); code != 0 {
		t.Fatalf("eerste run: code %d, %q", code, errs)
	}
	code, out, errs := exec(t, env, "--adapter", "fake", "--json", "install", "--config", path, "--yes")
	if code != 0 || strings.Contains(errs, "bestaat al") {
		t.Fatalf("tweede run: code %d, %q", code, errs)
	}
	var res coreRunJSON
	if err := json.Unmarshal([]byte(out), &res); err != nil || len(res.Steps) != 5 {
		t.Fatalf("json: %v\n%s", err, out)
	}
	for _, s := range res.Steps {
		if s.Status != "already_done" {
			t.Errorf("%s: %s", s.Name, s.Status)
		}
	}
}

// De echte adapter zonder --address, --token-id en FOSYX_PVE_TOKEN geeft exitcode 2 (verkeerd
// gebruik) met een leesbare melding (nooit een vraag om invoer).
func TestInstallRealAdapterWithoutConnectionDetailsIsReadableUsageError(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	code, _, errs := exec(t, env, "--adapter", "real", "install", "--config", path, "--yes")
	if code != 2 || !strings.Contains(errs, "FOSYX_PVE_TOKEN") || !strings.Contains(errs, "--adapter fake") || strings.Contains(errs, "goroutine") {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
}

func TestInstallEndShowsLoginURLAndModulesText(t *testing.T) {
	t.Setenv("FOSYX_ADMIN_PASSWORD", "pw-eindtekst-1")
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "install", "--config", path, "--yes")
	if code != 0 {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	if !strings.Contains(out, "URL: https://fosyx.example.org\n") {
		t.Errorf("inlog-URL ontbreekt:\n%s", out)
	}
	for _, want := range []string{"FosyxLog", "FosyxData", "FosyxDBM", "FosyxERP", "vanuit Fosyx Core"} {
		if !strings.Contains(out, want) {
			t.Errorf("modules-tekst mist %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "pw-eindtekst-1") {
		t.Errorf("wachtwoord in uitvoer:\n%s", out)
	}
}

func TestInstallJSONHasURLAndStepStatusWithoutPassword(t *testing.T) {
	t.Setenv("FOSYX_ADMIN_PASSWORD", "pw-json-geheim-2")
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "--json", "install", "--config", path, "--yes")
	if code != 0 {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	var got struct {
		URL   string `json:"url"`
		Steps []struct{ Name, Status string }
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("json: %v\n%s", err, out)
	}
	// Rechtgezet: in JSON staat nu de URL op het IPv4-adres van de Core-container (nepadres 192.168.100.10).
	if got.URL != "https://192.168.100.10/" || len(got.Steps) != 5 {
		t.Fatalf("url %q, stappen %+v", got.URL, got.Steps)
	}
	for _, s := range got.Steps {
		if s.Status == "" {
			t.Errorf("stap %s zonder status", s.Name)
		}
	}
	if strings.Contains(out, "pw-json-geheim-2") || strings.Contains(strings.ToLower(out), "\"password\"") {
		t.Errorf("wachtwoord in JSON:\n%s", out)
	}
}

func TestInstallURLUsesIPWhenDomainIsAnIP(t *testing.T) {
	t.Setenv("FOSYX_ADMIN_PASSWORD", "pw-ip-3")
	cfg := `{"host":"pve.lan","storage":"local-lvm","bridge":"vmbr0","dhcp":true,"name":"fosyx","domain":"192.168.1.50","admin":{"username":"beheerder","password_ref":"env:FOSYX_ADMIN_PASSWORD"}}`
	path := writeInstallFile(t, "install.json", cfg)
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "--json", "install", "--config", path, "--yes")
	if code != 0 {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	var got struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("json: %v\n%s", err, out)
	}
	// Rechtgezet: in JSON staat nu de URL op het IPv4-adres van de Core-container (nepadres 192.168.100.10).
	if got.URL != "https://192.168.100.10/" {
		t.Errorf("url = %q", got.URL)
	}
}

// generatedPasswordJSON vraagt om een gegenereerd wachtwoord (secret:-verwijzing).
const generatedPasswordJSON = `{"host":"pve.lan","storage":"local-lvm","bridge":"vmbr0","dhcp":true,"name":"fosyx","domain":"example.org","admin":{"username":"beheerder","password_ref":"secret:admin-password"}}`

func TestShowAdminPasswordIsRejectedWithExit2AndChangesNothing(t *testing.T) {
	for _, cmd := range []string{"install", "wizard"} {
		path := writeInstallFile(t, "install.json", generatedPasswordJSON)
		env, dir := installEnv(t)
		args := []string{"--adapter", "fake", cmd, "--show-admin-password"}
		if cmd == "install" {
			args = []string{"--adapter", "fake", cmd, "--config", path, "--yes", "--show-admin-password"}
		}
		code, out, errs := exec(t, env, args...)
		if code != 2 || !strings.Contains(errs, "onbekende optie: --show-admin-password") || out != "" {
			t.Errorf("%s: code %d, stdout %q, stderr %q", cmd, code, out, errs)
		}
		if _, err := os.Stat(filepath.Join(dir, "admin-password.enc")); err == nil {
			t.Errorf("%s: er is toch iets aangemaakt", cmd)
		}
	}
}

func TestHelpDoesNotMentionShowAdminPassword(t *testing.T) {
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--help")
	if code != 0 || strings.Contains(out+errs, "show-admin-password") {
		t.Errorf("code %d, uitvoer %q %q", code, out, errs)
	}
}

func TestInstallWithoutFlagPointsToFileAndHidesPassword(t *testing.T) {
	path := writeInstallFile(t, "install.json", generatedPasswordJSON)
	env, dir := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "install", "--config", path, "--yes")
	if code != 0 {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	if !strings.Contains(out, "admin-password.enc") {
		t.Errorf("verwijzing naar het bestand ontbreekt:\n%s", out)
	}
	// De datamap bevat de testnaam en kan zelf een lange letter-cijferreeks zijn; haal hem weg.
	shown := strings.ReplaceAll(out+errs, dir, "")
	if tok := regexp.MustCompile(`[A-Za-z0-9]{24}`).FindString(shown); tok != "" {
		t.Errorf("mogelijk wachtwoord %q in uitvoer:\n%s", tok, shown)
	}
	svc, err := secrets.NewService()
	if err != nil {
		t.Fatal(err)
	}
	pw, err := secrets.RevealAdminPassword(svc, filepath.Join(dir, "admin-password.enc"))
	if err != nil || pw == "" {
		t.Fatalf("bewaard wachtwoord: %q, %v", pw, err)
	}
	if strings.Contains(out, pw) || strings.Contains(errs, pw) {
		t.Errorf("wachtwoord in uitvoer")
	}
}

func TestInstallJSONNeverContainsPassword(t *testing.T) {
	path := writeInstallFile(t, "install.json", generatedPasswordJSON)
	env, dir := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "--json", "install", "--config", path, "--yes")
	if code != 0 {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	var doc map[string]any
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("stdout is geen enkel JSON-document: %v\n%s", err, out)
	}
	svc, err := secrets.NewService()
	if err != nil {
		t.Fatal(err)
	}
	pw, err := secrets.RevealAdminPassword(svc, filepath.Join(dir, "admin-password.enc"))
	if err != nil || pw == "" {
		t.Fatalf("bewaard wachtwoord: %q, %v", pw, err)
	}
	if strings.Contains(out, pw) || strings.Contains(errs, pw) || strings.Contains(out, "Beheerderswachtwoord") {
		t.Errorf("wachtwoord in JSON-uitvoer:\n%s\n%s", out, errs)
	}
}

func TestAdminPasswordFileHasNoReadablePassword(t *testing.T) {
	path := writeInstallFile(t, "install.json", generatedPasswordJSON)
	env, dir := installEnv(t)
	code, _, errs := exec(t, env, "--adapter", "fake", "install", "--config", path, "--yes")
	if code != 0 {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	data, err := os.ReadFile(filepath.Join(dir, "admin-password.enc"))
	if err != nil || len(data) == 0 {
		t.Fatalf("bestand: %v (%d bytes)", err, len(data))
	}
	svc, err := secrets.NewService()
	if err != nil {
		t.Fatal(err)
	}
	pw, err := secrets.RevealAdminPassword(svc, filepath.Join(dir, "admin-password.enc"))
	if err != nil || pw == "" || strings.Contains(string(data), pw) {
		t.Errorf("admin-password.enc bevat het wachtwoord leesbaar of is onleesbaar: %v", err)
	}
}
