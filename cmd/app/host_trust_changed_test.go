package main

import (
	"strings"
	"testing"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/platform"
)

// storedFingerprint leest de bewaarde vingerafdruk van een host uit host_keys.
func storedFingerprint(t *testing.T, dir, name string) string {
	t.Helper()
	db, err := platform.OpenDB("sqlite:" + dir + "/app.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var fp string
	if err := db.QueryRow(`SELECT fingerprint FROM host_keys WHERE name = ?`, name).Scan(&fp); err != nil {
		t.Fatalf("bewaarde vingerafdruk lezen: %v", err)
	}
	return fp
}

func TestHostTrustChangedKeyScenarioEndToEnd(t *testing.T) {
	dir := t.TempDir()
	fake := adapters.FakeFingerprint
	changed := adapters.ChangedFingerprint

	// Zonder terminal en zonder vlag: exitcode 2, niets bewaard.
	code, _, errs := secretCLI(t, dir, "", "--adapter", "fake", "host", "trust", "pve1")
	if code != 2 || !strings.Contains(errs, "--hostkey-fingerprint") {
		t.Fatalf("zonder vlag: code %d, stderr %q", code, errs)
	}

	// Eerste vertrouwen met de standaard nepvingerafdruk.
	code, _, errs = secretCLI(t, dir, "", "--adapter", "fake", "host", "trust", "pve1", "--hostkey-fingerprint", fake)
	if code != 0 {
		t.Fatalf("eerste trust: code %d, stderr %q", code, errs)
	}
	if got := storedFingerprint(t, dir, "pve1"); got != fake {
		t.Fatalf("bewaard %q, verwacht %q", got, fake)
	}

	// Gewijzigd scenario zonder vlag: exitcode 2 komt vóór de sleutelcontrole.
	code, _, _ = secretCLI(t, dir, "", "--adapter", "fake", "--scenario", "sleutel-gewijzigd", "host", "trust", "pve1")
	if code != 2 {
		t.Fatalf("gewijzigd zonder vlag: code %d, verwacht 2", code)
	}

	// Gewijzigd scenario met de vlag (oude en nieuwe vingerafdruk): geweigerd met exitcode 1.
	for _, flag := range []string{fake, changed} {
		code, _, errs = secretCLI(t, dir, "", "--adapter", "fake", "--scenario", "sleutel-gewijzigd",
			"host", "trust", "pve1", "--hostkey-fingerprint", flag)
		if code != 1 {
			t.Fatalf("vlag %s: code %d, stderr %q", flag, code, errs)
		}
		if !strings.Contains(errs, "GEWIJZIGD") || !strings.Contains(errs, fake) || !strings.Contains(errs, changed) {
			t.Errorf("vlag %s: waarschuwing mist oude of nieuwe vingerafdruk: %q", flag, errs)
		}
		if got := storedFingerprint(t, dir, "pve1"); got != fake {
			t.Errorf("bewaarde vingerafdruk gewijzigd naar %q", got)
		}
	}
}
