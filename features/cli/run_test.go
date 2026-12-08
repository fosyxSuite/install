package cli

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestRunHelp(t *testing.T) {
	tests := []struct {
		name string
		lang string
		args []string
		want []string
	}{
		{"algemene hulp", "", []string{"help"}, []string{"\nCommando's:\n", "\n  host check ", "\n  config validate ", "\n  config show ", "\nVoorbeelden:\n", "\napp version --json\n"}},
		{"Engelse hulp", "en", []string{"help"}, []string{"\nCommands:\n", "\nExamples:\n", "\napp version --json\n"}},
		{"hulp bij help", "", []string{"help", "--help"}, []string{"Gebruik:\n  app help\n", "Voorbeelden:\napp help\n"}},
		{"hulp bij version", "", []string{"version", "--help"}, []string{"Gebruik:\n  app version [--json]\n", "Voorbeelden:\napp version\napp version --json\n"}},
		{"hulp bij status", "", []string{"status", "-h"}, []string{"Gebruik:\n  app status [--json]\n", "Voorbeelden:\napp status\napp status --json\n"}},
		{"hulp bij host check", "", []string{"host", "check", "--help"}, []string{"Gebruik:", "--cert-fingerprint HEX", "\nVoorbeelden:\napp --adapter fake host check demo\n"}},
		{"hulp bij config validate", "", []string{"config", "validate", "--help"}, []string{"Gebruik:", "--config PAD|-", `"password_ref":"env:FOSYX_ADMIN_PASSWORD"`, "\napp config validate --config install.json\n"}},
		{"Engelse hulp bij config show", "en", []string{"config", "show", "--help"}, []string{"Usage:", "Use - as the path", "\napp config show --config install.json\n"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("APP_LANG", tc.lang)
			var stdout, stderr bytes.Buffer
			if code := Run(tc.args, &stdout, &stderr, "1.2.3"); code != 0 || stderr.Len() != 0 {
				t.Fatalf("code %d, stderr %q", code, stderr.String())
			}
			for _, want := range tc.want {
				if !strings.Contains(stdout.String(), want) {
					t.Errorf("mist %q in:\n%s", want, stdout.String())
				}
			}
		})
	}
}

func TestRunVersion(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"version"}, "app version 1.2.3\n"},
		{[]string{"--version"}, "app version 1.2.3\n"},
		{[]string{"version", "--json"}, "{\"version\":\"1.2.3\"}\n"},
		{[]string{"--json", "version"}, "{\"version\":\"1.2.3\"}\n"},
	} {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := Run(tc.args, &stdout, &stderr, "1.2.3")
			if code != 0 || stdout.String() != tc.want || stderr.Len() != 0 {
				t.Errorf("code %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
			}
		})
	}
}

func TestRunErrorsGoToStderr(t *testing.T) {
	for _, tc := range []struct {
		name, lang string
		args       []string
		code       int
		want       string
	}{
		{"onbekend", "", []string{"onbekend"}, 2, "onbekend commando \"onbekend\"\nZie 'app help'."},
		{"Engels", "en", []string{"unknown"}, 2, "unknown command \"unknown\"\nSee 'app help'."},
		{"ongeldige optie", "", []string{"version", "--onzin"}, 2, "onverwacht argument \"--onzin\" voor 'app version'\nZie 'app help'."},
		{"status met ongeldige DSN", "", []string{"status"}, 1, "ongeldige DB_DSN. Gebruik sqlite:<pad> met een bestandspad"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("APP_LANG", tc.lang)
			t.Setenv("FOSYX_PVE_TOKEN", "")
			t.Setenv("DB_DSN", "postgres://localhost/app")
			t.Setenv("DATA_DIR", t.TempDir())
			var stdout, stderr bytes.Buffer
			code := Run(tc.args, &stdout, &stderr, "1.2.3")
			if code != tc.code || stdout.Len() != 0 || stderr.String() != tc.want+"\n" {
				t.Errorf("code %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
			}
		})
	}
}

func TestRunRedactsSecretsInBothStreams(t *testing.T) {
	const secret = `geheim\"met-aanhalingsteken`
	t.Setenv("APP_LANG", "")
	t.Setenv("APP_SCENARIO", "")
	t.Setenv("FOSYX_PVE_TOKEN", secret)

	var stdout, stderr bytes.Buffer
	code := Run([]string{secret}, &stdout, &stderr, "1.2.3")
	if code != 2 || stdout.Len() != 0 || stderr.String() != "onbekend commando \"***\"\nZie 'app help'.\n" {
		t.Fatalf("code %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}

	// Hersteld: 'host check NAAM' zonder opties controleert nu een geregistreerde host; het
	// directe gedrag (naam als adres) vraagt een adapteroptie, hier --node.
	stderr.Reset()
	code = Run([]string{"--adapter", "fake", "host", "check", "--node", "pve", secret}, &stdout, &stderr, "1.2.3")
	if code != 0 || stderr.Len() != 0 || strings.Contains(stdout.String(), secret) || !strings.Contains(stdout.String(), "***") {
		t.Fatalf("code %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}

	stdout.Reset()
	code = Run([]string{"--adapter", "fake", "host", "check", "--node", "pve", secret, "--json"}, &stdout, &stderr, "1.2.3")
	if code != 0 || stderr.Len() != 0 || !strings.Contains(stdout.String(), `"host":"***"`) {
		t.Fatalf("code %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("niet beschikbaar")
}

func TestRunReportsOutputFailure(t *testing.T) {
	t.Setenv("APP_LANG", "")
	t.Setenv("FOSYX_PVE_TOKEN", "")
	var stderr bytes.Buffer
	code := Run([]string{"version", "--json"}, failingWriter{}, &stderr, "1.2.3")
	if code != 1 || stderr.String() != "Uitvoer schrijven is mislukt.\n" {
		t.Fatalf("code %d, stderr %q", code, stderr.String())
	}
}
