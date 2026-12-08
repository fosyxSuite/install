package main

import (
	"strings"
	"testing"
)

// Een configbestand zonder "host" is ongeldig: exitcode 2, melding over het veld, en er wordt
// geen installatie aangemaakt (app status bij dezelfde, verse datamap blijft leeg).
func TestInstallConfigWithoutHostIsUsageErrorAndCreatesNothing(t *testing.T) {
	path := writeInstallFile(t, "install.json",
		`{"storage":"local-lvm","bridge":"vmbr0","dhcp":true,"name":"fosyx","domain":"example.org","admin":{"username":"beheerder","password_ref":"env:FOSYX_ADMIN_PASSWORD"}}`)
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "--scenario", "database-faalt", "install", "--config", path, "--yes")
	if code != 2 || out != "" {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errs)
	}
	if !strings.Contains(errs, `Verplicht veld "host" ontbreekt`) {
		t.Errorf("melding mist het veld host:\n%s", errs)
	}
	code, out, errs = exec(t, env, "status")
	if code != 0 || out != "geen installaties\n" || errs != "" {
		t.Errorf("status na ongeldige config: code %d, stdout %q, stderr %q", code, out, errs)
	}
}
