package main

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func registerRun(t *testing.T, env map[string]string, scenario string, extra ...string) (int, string, string) {
	t.Helper()
	t.Setenv("FOSYX_ADMIN_PASSWORD", "pw-acceptatie-1")
	path := writeInstallFile(t, "min.json", minimalInstallJSON)
	env["FOSYX_FAKE_CORE_HOSTS"] = scenario
	args := append([]string{"--adapter", "fake", "install", "--config", path, "--yes"}, extra...)
	return exec(t, env, args...)
}

func TestInstallRegistersHostAsLastStep(t *testing.T) {
	env, _ := installEnv(t)
	code, out, errs := registerRun(t, env, "ok")
	if code != 0 || errs != "" {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	i, j := strings.Index(out, "database inrichten"), strings.Index(out, "host registreren: aangemaakt\n")
	if i < 0 || j < i {
		t.Errorf("registratie ontbreekt of staat niet na database:\n%s", out)
	}
	if strings.Contains(out, "fake-token-secret") {
		t.Errorf("token in uitvoer:\n%s", out)
	}
}

func TestInstallJSONHasHostRegisteredAndNoToken(t *testing.T) {
	env, _ := installEnv(t)
	code, out, errs := registerRun(t, env, "ok", "--json")
	if code != 0 || errs != "" {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	var doc map[string]any
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["host_registered"] != true || strings.Contains(out, "fake-token-secret") {
		t.Errorf("json: %s", out)
	}
}

func TestInstallJSONHostRegistrationHasTokenIDRoleAndPrivileges(t *testing.T) {
	env, _ := installEnv(t)
	code, out, errs := registerRun(t, env, "ok", "--json")
	if code != 0 || errs != "" {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	var doc struct {
		Reg struct {
			TokenID    string   `json:"token_id"`
			Privsep    bool     `json:"privsep"`
			Role       string   `json:"role"`
			Privileges []string `json:"privileges"`
			Address    string   `json:"address"`
			Port       int      `json:"port"`
		} `json:"host_registration"`
	}
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatal(err)
	}
	r := doc.Reg
	if r.TokenID != "root@pam!fosyx-core" || !r.Privsep || r.Role != "FosyxCore" || r.Port != 8006 || r.Address == "" || len(r.Privileges) == 0 {
		t.Errorf("host_registration: %+v", r)
	}
	if reflect.DeepEqual(r.Privileges, []string{}) || strings.Contains(out, "fake-token-secret") {
		t.Errorf("rechten of token: %s", out)
	}
}

func TestInstallEmptyFakeCoreHostsMeansOk(t *testing.T) {
	env, _ := installEnv(t)
	code, out, errs := registerRun(t, env, "")
	if code != 0 || !strings.Contains(out, "host registreren: aangemaakt\n") {
		t.Errorf("code %d, %q:\n%s", code, errs, out)
	}
}

func TestInstallJSONRegistrationFailureHasHostRegisteredFalse(t *testing.T) {
	env, _ := installEnv(t)
	code, out, errs := registerRun(t, env, "registratie-faalt", "--json")
	if code != 1 {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errs)
	}
	if strings.Contains(out, "fake-token-secret") || strings.Contains(errs, "fake-token-secret") {
		t.Errorf("token in uitvoer:\n%s\n%s", out, errs)
	}
	var doc map[string]any
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("stdout is geen één geldig JSON-document: %v\n%s", err, out)
	}
	v, has := doc["host_registered"]
	if !has || v != false {
		t.Errorf("host_registered moet false zijn en aanwezig: %s", out)
	}
	if _, has := doc["host_registration"]; has {
		t.Errorf("host_registration hoort er niet te zijn: %s", out)
	}
}

func TestInstallSecondRunSkipsHostRegistration(t *testing.T) {
	env, _ := installEnv(t)
	if code, _, errs := registerRun(t, env, "ok"); code != 0 {
		t.Fatalf("eerste run: %d %q", code, errs)
	}
	code, out, errs := registerRun(t, env, "ok")
	if code != 0 || !strings.Contains(out, "host registreren: overgeslagen") || strings.Contains(out, "host registreren: aangemaakt") {
		t.Errorf("tweede run: code %d, %q:\n%s", code, errs, out)
	}
}

func TestInstallExistingTokenWithoutHostIsReplacedAndRegistered(t *testing.T) {
	env, _ := installEnv(t)
	code, out, errs := registerRun(t, env, "token-bestaat")
	if code != 0 || !strings.Contains(out, "host registreren: aangemaakt") {
		t.Errorf("code %d, %q:\n%s", code, errs, out)
	}
}

func TestInstallRegistrationFailureExplainsManualAddKeepsCoreExit1(t *testing.T) {
	for _, sc := range []string{"registratie-faalt", "token-faalt", "niet-verbonden"} {
		env, _ := installEnv(t)
		code, out, errs := registerRun(t, env, sc)
		if code != 1 || out != "" {
			t.Fatalf("%s: code %d, stdout %q", sc, code, out)
		}
		if !strings.Contains(errs, "Hosts → Host toevoegen") || strings.Contains(errs, "teruggedraaid") || strings.Contains(errs, "fake-token-secret") {
			t.Errorf("%s: stderr:\n%s", sc, errs)
		}
	}
}

func TestInstallCELimitRefusesSecondHost(t *testing.T) {
	env, _ := installEnv(t)
	code, _, errs := registerRun(t, env, "ce-limiet")
	if code != 1 || !strings.Contains(errs, "één host") || strings.Contains(errs, "teruggedraaid") {
		t.Errorf("code %d:\n%s", code, errs)
	}
}

func TestInstallWithoutFakeCoreHostsVariableRegistersHost(t *testing.T) {
	t.Setenv("FOSYX_ADMIN_PASSWORD", "pw-acceptatie-1")
	path := writeInstallFile(t, "min.json", minimalInstallJSON)
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "install", "--config", path, "--yes")
	if code != 0 || !strings.Contains(out, "host registreren: aangemaakt\n") {
		t.Errorf("code %d, %q:\n%s", code, errs, out)
	}
}

func TestInstallJSONWithoutFakeCoreHostsVariableHasHostRegisteredTrue(t *testing.T) {
	t.Setenv("FOSYX_ADMIN_PASSWORD", "pw-acceptatie-1")
	path := writeInstallFile(t, "min.json", minimalInstallJSON)
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "install", "--config", path, "--yes", "--json")
	if code != 0 {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	var doc map[string]any
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("geen geldige JSON: %v\n%s", err, out)
	}
	if doc["host_registered"] != true {
		t.Errorf("host_registered moet true zijn: %s", out)
	}
	for _, key := range []string{"status", "steps", "stappen", "url"} {
		if _, has := doc[key]; !has {
			t.Errorf("sleutel %q ontbreekt: %s", key, out)
		}
	}
}
