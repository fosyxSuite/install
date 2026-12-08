package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigCommandsWithFile(t *testing.T) {
	t.Setenv("APP_LANG", "")
	t.Setenv("FOSYX_PVE_TOKEN", "")
	const password = "voorbeeld-onbewerkt-wachtwoord"
	for _, tc := range []struct {
		name, command, content string
		flags                  []string
		code                   int
		wantOut, wantErr       []string
		forbidden              string
	}{
		{
			name: "geldig bestand", command: "validate", content: validInstallJSON, code: 0,
			wantOut: []string{"configuratie geldig\n"},
		},
		{
			name: "ontbrekende opslag", command: "validate", code: 2,
			content: strings.Replace(validInstallJSON, `"storage": "local-lvm",`, "", 1),
			wantErr: []string{`"storage"`, "ontbreekt", "Voorbeeld", `"storage":"local-lvm"`},
		},
		{
			name: "domeinvlag overschrijft bestand", command: "show", content: validInstallJSON, code: 0,
			flags: []string{"--domain", "a.nl"}, wantOut: []string{"domain", "a.nl"}, forbidden: "b.nl",
		},
		{
			name: "wachtwoord in bestand", command: "validate", code: 2,
			content: strings.Replace(validInstallJSON, `"username":`, `"password":"`+password+`","username":`, 1),
			flags:   []string{"--admin-password-ref", "secret:core"},
			wantErr: []string{"wachtwoord", "niet toegestaan", "admin.password_ref"}, forbidden: password,
		},
		{
			name: "verplicht veld uit vlag", command: "validate", code: 0,
			content: strings.Replace(validInstallJSON, `"storage": "local-lvm",`, "", 1),
			flags:   []string{"--storage", "data"}, wantOut: []string{"configuratie geldig\n"},
		},
		{
			name: "leetekst overschrijft verplicht veld", command: "validate", content: validInstallJSON, code: 2,
			flags: []string{"--domain="}, wantErr: []string{`"domain"`, "ontbreekt"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "install.json")
			if err := os.WriteFile(path, []byte(tc.content), 0600); err != nil {
				t.Fatal(err)
			}
			args := append([]string{"config", tc.command, "--config", path}, tc.flags...)
			var stdout, stderr bytes.Buffer
			code := Run(args, &stdout, &stderr, "1.2.3")
			if code != tc.code {
				t.Fatalf("exitcode %d, verwacht %d, stdout %q, stderr %q", code, tc.code, stdout.String(), stderr.String())
			}
			assertConfigStream(t, "stdout", stdout.String(), tc.wantOut)
			assertConfigStream(t, "stderr", stderr.String(), tc.wantErr)
			if tc.forbidden != "" && strings.Contains(stdout.String()+stderr.String(), tc.forbidden) {
				t.Fatal("uitvoer bevat een geweigerde of overschreven waarde")
			}
		})
	}
}

func TestConfigCommandsWithStdinAndJSON(t *testing.T) {
	t.Setenv("APP_LANG", "")
	t.Setenv("FOSYX_PVE_TOKEN", "")
	t.Setenv("FOSYX_ADMIN_PASSWORD", "verborgen-voorbeeldwaarde")
	for _, tc := range []struct {
		name, command string
		flags         []string
		check         func(*testing.T, []byte)
	}{
		{
			name: "valideren", command: "validate",
			check: func(t *testing.T, data []byte) {
				var result map[string]bool
				if err := json.Unmarshal(data, &result); err != nil || len(result) != 1 || !result["valid"] {
					t.Fatalf("onverwacht validatieresultaat: %s", data)
				}
			},
		},
		{
			name: "tonen met statische override", command: "show",
			flags: []string{"--ip", "192.0.2.9/24"},
			check: func(t *testing.T, data []byte) {
				want := validInstallConfig()
				want.DHCP, want.IP = false, "192.0.2.9/24"
				var result installConfig
				if err := json.Unmarshal(data, &result); err != nil || result != want {
					t.Fatalf("onverwachte configuratie: %s", data)
				}
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := append([]string{"config", tc.command, "--config", "-", "--json"}, tc.flags...)
			var stdout, stderr bytes.Buffer
			code := run(args, strings.NewReader(validInstallJSON), &stdout, &stderr, "1.2.3")
			if code != 0 || stderr.Len() != 0 {
				t.Fatalf("exitcode %d, stderr %q", code, stderr.String())
			}
			if strings.Contains(stdout.String(), "verborgen-voorbeeldwaarde") {
				t.Fatal("configuratie-uitvoer bevat de waarde van de omgevingsvariabele")
			}
			tc.check(t, stdout.Bytes())
		})
	}
}

func TestConfigReadFailureAndUnknownFlag(t *testing.T) {
	t.Setenv("APP_LANG", "")
	t.Setenv("FOSYX_PVE_TOKEN", "")
	missing := filepath.Join(t.TempDir(), "bestaat-niet.json")
	for _, tc := range []struct {
		name string
		args []string
		code int
		want string
	}{
		{"leesfout", []string{"--config", missing}, 1, "Configuratie lezen is mislukt"},
		{"ontbrekende bron", nil, 2, "--config"},
		{"onbekende vlag", []string{"--config", "-", "--password=verboden-voorbeeld"}, 2, "controleer de opties"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			args := append([]string{"config", "validate"}, tc.args...)
			code := run(args, strings.NewReader(validInstallJSON), &stdout, &stderr, "1.2.3")
			if code != tc.code || stdout.Len() != 0 {
				t.Fatalf("exitcode %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
			}
			assertConfigStream(t, "stderr", stderr.String(), []string{tc.want})
			if strings.Contains(stderr.String(), "verboden-voorbeeld") {
				t.Fatal("de foutmelding bevat de opgegeven vlagwaarde")
			}
		})
	}
}

func assertConfigStream(t *testing.T, stream, got string, want []string) {
	t.Helper()
	if len(want) == 0 && got != "" {
		t.Errorf("%s moet leeg zijn, kreeg %q", stream, got)
	}
	for _, part := range want {
		if !strings.Contains(got, part) {
			t.Errorf("%s mist %q in %q", stream, part, got)
		}
	}
}
