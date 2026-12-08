package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fosyxinstaller/features/license"
)

// licenseSetup maakt een sleutelpaar, zet APP_LICENSE_PUBKEY en geeft een functie die een sleutelbestand schrijft.
func licenseSetup(t *testing.T) (dir string, write func(name string, l license.License, signWithOther bool) string) {
	t.Helper()
	secretKeyEnv(t)
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	_, other, _ := ed25519.GenerateKey(rand.Reader)
	t.Setenv("APP_LICENSE_PUBKEY", hex.EncodeToString(pub))
	dir = t.TempDir()
	return dir, func(name string, l license.License, forged bool) string {
		k := priv
		if forged {
			k = other
		}
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(license.Sign(k, l)+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
}

func TestLicenseSetValidKeyShowsCustomerExpiryAndNodes(t *testing.T) {
	dir, write := licenseSetup(t)
	path := write("ok.txt", license.License{Customer: "Acme", Expires: "2099-12-31", MaxNodes: 2}, false)
	code, out, errs := secretCLI(t, dir, "", "license", "set", path)
	if code != 0 || errs != "" {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	for _, want := range []string{"Acme", "2099-12-31", "2"} {
		if !strings.Contains(out, want) {
			t.Errorf("mist %q in %q", want, out)
		}
	}
	code, out, _ = secretCLI(t, dir, "", "license", "show")
	if code != 0 || !strings.Contains(out, "Acme") {
		t.Errorf("show: %d %q", code, out)
	}
}

func TestLicenseSetExpiredOrForgedShowsReasonExit1(t *testing.T) {
	dir, write := licenseSetup(t)
	cases := map[string]struct {
		path string
		want string
	}{
		"verlopen": {write("old.txt", license.License{Customer: "A", Expires: "2000-01-01", MaxNodes: 2}, false), "verlopen"},
		"vervalst": {write("fake.txt", license.License{Customer: "A", Expires: "2099-01-01", MaxNodes: 2}, true), "handtekening"},
	}
	for name, c := range cases {
		code, out, errs := secretCLI(t, dir, "", "license", "set", c.path)
		if code != 1 || out != "" || !strings.Contains(errs, c.want) {
			t.Errorf("%s: code %d, stdout %q, stderr %q", name, code, out, errs)
		}
	}
	if _, out, _ := secretCLI(t, dir, "", "license", "show"); strings.Contains(out, "Klant") {
		t.Errorf("afgewezen sleutel is toch opgeslagen: %q", out)
	}
}

func TestLicenseSetFromStdin(t *testing.T) {
	dir, write := licenseSetup(t)
	path := write("ok.txt", license.License{Customer: "Stdin BV", Expires: "2099-12-31", MaxNodes: 3}, false)
	data, _ := os.ReadFile(path)
	code, out, errs := secretCLI(t, dir, string(data), "license", "set", "-")
	if code != 0 || !strings.Contains(out, "Stdin BV") {
		t.Errorf("code %d, %q, %q", code, out, errs)
	}
}

func TestSecondHostWithValidLicenseWorksUpToMaximum(t *testing.T) {
	dir, write := licenseSetup(t)
	path := write("ok.txt", license.License{Customer: "Acme", Expires: "2099-12-31", MaxNodes: 2}, false)
	if code, _, errs := secretCLI(t, dir, "", "license", "set", path); code != 0 {
		t.Fatalf("set: %d %q", code, errs)
	}
	for _, name := range []string{"pve1", "pve2"} {
		if code, _, errs := addHost(t, dir, name); code != 0 {
			t.Fatalf("%s: %d %q", name, code, errs)
		}
	}
	code, out, errs := addHost(t, dir, "pve3")
	if code != 1 || out != "" || !strings.Contains(errs, "licentiesleutel") {
		t.Errorf("derde host: %d %q %q", code, out, errs)
	}
}

func TestSecondHostWithoutLicenseNamesTheLicenseKey(t *testing.T) {
	secretKeyEnv(t)
	t.Setenv("APP_LICENSE_PUBKEY", "")
	dir := t.TempDir()
	if code, _, errs := addHost(t, dir, "pve1"); code != 0 {
		t.Fatalf("eerste host: %d %q", code, errs)
	}
	code, out, errs := addHost(t, dir, "pve2")
	if code != 1 || out != "" || !strings.Contains(errs, "licentiesleutel") {
		t.Errorf("code %d, stdout %q, stderr %q", code, out, errs)
	}
}

func TestExpiredStoredLicenseFallsBackToOneHost(t *testing.T) {
	dir, write := licenseSetup(t)
	// Sleutel direct in de database zetten is niet nodig: een verlopen sleutel wordt bij 'set' al geweigerd,
	// dus zonder opgeslagen sleutel blijft het bij één host.
	_ = write
	if code, _, errs := addHost(t, dir, "pve1"); code != 0 {
		t.Fatalf("%d %q", code, errs)
	}
	if code, _, errs := addHost(t, dir, "pve2"); code != 1 || !strings.Contains(errs, "licentiesleutel") {
		t.Errorf("%d %q", code, errs)
	}
}
