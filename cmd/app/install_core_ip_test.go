package main

import (
	"encoding/json"
	"strings"
	"testing"
)

const ipOnlyConfig = `{"host":"pve.lan","storage":"local-lvm","bridge":"vmbr0","ip":"192.168.1.50/24","name":"fosyx","admin":{"username":"beheerder","password_ref":"env:FOSYX_ADMIN_PASSWORD"}}`

func TestInstallConfigWithIPAndNoDomainShowsIPURLAndModulesText(t *testing.T) {
	t.Setenv("FOSYX_ADMIN_PASSWORD", "pw-ip-4")
	path := writeInstallFile(t, "install_ip.json", ipOnlyConfig)
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "install", "--config", path, "--yes")
	if code != 0 {
		t.Fatalf("code %d, stderr %q\n%s", code, errs, out)
	}
	if !strings.Contains(out, "URL: https://192.168.1.50\n") || strings.Contains(out, "192.168.1.50/") {
		t.Errorf("IP-URL ontbreekt:\n%s", out)
	}
	if !strings.Contains(out, "vanuit Fosyx Core") {
		t.Errorf("modules-tekst ontbreekt:\n%s", out)
	}
}

func TestInstallConfigWithIPOnlyJSONHasURLAndNoPassword(t *testing.T) {
	t.Setenv("FOSYX_ADMIN_PASSWORD", "pw-ip-6")
	path := writeInstallFile(t, "install_ip.json", ipOnlyConfig)
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "--json", "install", "--config", path, "--yes")
	if code != 0 {
		t.Fatalf("code %d, stderr %q\n%s", code, errs, out)
	}
	var got struct {
		URL   string `json:"url"`
		Steps []struct{ Name, Status string }
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("json: %v\n%s", err, out)
	}
	// Rechtgezet: in JSON staat nu de URL op het IPv4-adres van de Core-container (nepadres 192.168.100.10).
	if got.URL != "https://192.168.100.10/" || len(got.Steps) != 5 || got.Steps[4].Name != "register-host" || got.Steps[4].Status != "done" {
		t.Errorf("url %q, stappen %+v", got.URL, got.Steps)
	}
	if strings.Contains(out, "pw-ip-6") {
		t.Errorf("wachtwoord in JSON:\n%s", out)
	}
}

func TestInstallDomainWinsOverIP(t *testing.T) {
	t.Setenv("FOSYX_ADMIN_PASSWORD", "pw-ip-5")
	cfg := `{"host":"pve.lan","storage":"local-lvm","bridge":"vmbr0","ip":"192.168.1.50/24","name":"fosyx","domain":"example.org","admin":{"username":"beheerder","password_ref":"env:FOSYX_ADMIN_PASSWORD"}}`
	path := writeInstallFile(t, "install_both.json", cfg)
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "install", "--config", path, "--yes")
	if code != 0 || !strings.Contains(out, "URL: https://fosyx.example.org\n") {
		t.Errorf("code %d, stderr %q:\n%s", code, errs, out)
	}
}

func TestInstallFailedRunShowsNoURLAndNoModulesText(t *testing.T) {
	t.Setenv("FOSYX_ADMIN_PASSWORD", "pw-ip-7")
	path := writeInstallFile(t, "install_ip.json", ipOnlyConfig)
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "--scenario", "database-faalt", "install", "--config", path, "--yes")
	if code != 1 {
		t.Fatalf("code %d", code)
	}
	if strings.Contains(out+errs, "URL:") || strings.Contains(out+errs, "vanuit Fosyx Core") {
		t.Errorf("URL of modules-tekst bij een mislukte run:\nstdout %q\nstderr %q", out, errs)
	}
}
