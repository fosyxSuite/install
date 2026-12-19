package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const verifySecret = "Geheim123!"

const verifyConfig = `{"host":"pve.lan","storage":"local-lvm","bridge":"vmbr0","dhcp":true,"name":"fosyx","domain":"example.org","admin":{"username":"beheerder","password_ref":"env:FOSYX_ADMIN_PASSWORD"}}`

// grepDir leest alle bestanden onder dir terug (zoals grep -r) en meldt treffers.
func grepDir(t *testing.T, dir, needle string) {
	t.Helper()
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if data, rerr := os.ReadFile(p); rerr == nil && strings.Contains(string(data), needle) {
			t.Errorf("%s bevat het wachtwoord", p)
		}
		return nil
	})
}

// Verificatie: de installatie levert een echt resultaat (register-host klaar) en het
// wachtwoord staat nergens: niet in uitvoer, niet in de datamap.
func TestPasswordNeverInOutputOrDataDirSuccessAndFailure(t *testing.T) {
	t.Setenv("FOSYX_ADMIN_PASSWORD", verifySecret)
	for _, scenario := range []string{"", "health-faalt"} {
		path := writeInstallFile(t, "install.json", verifyConfig)
		env, dir := installEnv(t)
		args := []string{"--adapter", "fake"}
		if scenario != "" {
			args = append(args, "--scenario", scenario)
		}
		args = append(args, "--json", "install", "--config", path, "--yes")
		code, out, errs := exec(t, env, args...)
		if scenario == "" {
			if code != 0 || !strings.Contains(out, "register-host") || !strings.Contains(out, "done") {
				t.Fatalf("installatie had geen effect: code %d, %q", code, out)
			}
		} else if code != 1 {
			t.Fatalf("%s: code %d", scenario, code)
		}
		if strings.Contains(out, verifySecret) || strings.Contains(errs, verifySecret) {
			t.Errorf("%q: wachtwoord in uitvoer", scenario)
		}
		grepDir(t, dir, verifySecret)
	}
}
