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
	if got.URL != "https://192.168.1.50" || len(got.Steps) != 4 {
		t.Errorf("url %q, stappen %+v", got.URL, got.Steps)
	}
	if strings.Contains(out, "pw-ip-6") {
		t.Errorf("wachtwoord in JSON:\n%s", out)
	}
}

// Rechtgezet: de inlog-URL is naam + "." + domein (zie coreURL en TestInstallEndShowsLoginURLAndModulesText); het domein in deze test is daarom "example.org" in plaats van "fosyx.example.org", dat een dubbele naam gaf.
func TestInstallDomainWinsOverIP(t *testing.T) {
	t.Setenv("FOSYX_ADMIN_PASSWORD", "pw-ip-5")
	cfg := strings.Replace(ipOnlyConfig, `"name":"fosyx"`, `"name":"fosyx","domain":"example.org"`, 1)
	path := writeInstallFile(t, "install_both.json", cfg)
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "install", "--config", path, "--yes")
	if code != 0 || !strings.Contains(out, "URL: https://fosyx.example.org\n") || strings.Contains(out, "URL: https://192") {
		t.Errorf("code %d, stderr %q:\n%s", code, errs, out)
	}
}

func TestInstallFailedRunShowsNoURLAndNoModulesText(t *testing.T) {
	t.Setenv("FOSYX_ADMIN_PASSWORD", "pw-ip-7")
	path := writeInstallFile(t, "install_ip.json", ipOnlyConfig)
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "--scenario", "health-faalt", "install", "--config", path, "--yes")
	if code == 0 {
		t.Fatalf("verwacht exitcode ≠ 0, stdout:\n%s", out)
	}
	all := out + errs
	if strings.Contains(all, "URL: https://") || strings.Contains(all, "vanuit Fosyx Core") {
		t.Errorf("URL of modules-tekst bij mislukte run:\n%s", all)
	}
}
