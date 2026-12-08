package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"fosyxinstaller/features/secrets"
)

func TestParseSecretSetArgs(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want secretSetArgs
	}{
		{[]string{"demo", "-"}, secretSetArgs{"demo", secretFromStdin, ""}},
		{[]string{"-", "demo"}, secretSetArgs{"demo", secretFromStdin, ""}},
		{[]string{"demo", "--file", "p.txt"}, secretSetArgs{"demo", secretFromFile, "p.txt"}},
		{[]string{"--file=p.txt", "demo"}, secretSetArgs{"demo", secretFromFile, "p.txt"}},
		{[]string{"demo", "--env", "VAR"}, secretSetArgs{"demo", secretFromEnv, "VAR"}},
		{[]string{"demo", "--env=VAR"}, secretSetArgs{"demo", secretFromEnv, "VAR"}},
	} {
		got, err := parseSecretSetArgs(tc.args)
		if err != nil || got != tc.want {
			t.Errorf("%v: %+v, %v; verwacht %+v", tc.args, got, err, tc.want)
		}
	}
}

func TestParseSecretSetArgsRejectsSecretsAndMisuse(t *testing.T) {
	for _, args := range [][]string{
		{}, {"demo"}, {"-"},
		{"demo", "-", "-"},
		{"demo", "-", "--env", "X"},
		{"demo", "--file", "a", "--env", "X"},
		{"demo", "--value", "abc-geheim"},
		{"demo", "--value=abc-geheim"},
		{"demo", "abc-geheim"},
		{"demo", "abc-geheim", "-"},
		{"demo", "--file"},
		{"demo", "--env="},
		{"bad name", "-"},
	} {
		_, err := parseSecretSetArgs(args)
		if !errors.Is(err, errSecretUsage) {
			t.Errorf("%v: fout %v, verwacht errSecretUsage", args, err)
			continue
		}
		if strings.Contains(err.Error(), "abc-geheim") {
			t.Errorf("%v: fout bevat het geheim: %q", args, err)
		}
	}
}

func TestReadSecretValue(t *testing.T) {
	file := filepath.Join(t.TempDir(), "token.txt")
	if err := os.WriteFile(file, []byte("uit-bestand\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	env := func(k string) string { return map[string]string{"VAR": "uit-env"}[k] }
	for _, tc := range []struct {
		name  string
		in    secretSetArgs
		stdin string
		want  string
	}{
		{"stdin met newline", secretSetArgs{Source: secretFromStdin}, "tok\n", "tok"},
		{"stdin met crlf", secretSetArgs{Source: secretFromStdin}, "tok\r\n", "tok"},
		{"stdin zonder newline", secretSetArgs{Source: secretFromStdin}, "tok", "tok"},
		{"meerdere regels", secretSetArgs{Source: secretFromStdin}, "a\nb\n", "a\nb"},
		{"bestand", secretSetArgs{Source: secretFromFile, Path: file}, "", "uit-bestand"},
		{"omgeving", secretSetArgs{Source: secretFromEnv, Path: "VAR"}, "", "uit-env"},
	} {
		got, err := readSecretValue(tc.in, strings.NewReader(tc.stdin), env)
		if err != nil || string(got) != tc.want {
			t.Errorf("%s: %q, %v; verwacht %q", tc.name, got, err, tc.want)
		}
	}
}

func TestReadSecretValueFailures(t *testing.T) {
	env := func(string) string { return "" }
	for _, tc := range []struct {
		name  string
		in    secretSetArgs
		stdin string
	}{
		{"leeg", secretSetArgs{Source: secretFromStdin}, ""},
		{"alleen newline", secretSetArgs{Source: secretFromStdin}, "\n"},
		{"bestand ontbreekt", secretSetArgs{Source: secretFromFile, Path: filepath.Join(t.TempDir(), "nee")}, ""},
		{"variabele leeg", secretSetArgs{Source: secretFromEnv, Path: "VAR"}, ""},
	} {
		if _, err := readSecretValue(tc.in, strings.NewReader(tc.stdin), env); !errors.Is(err, errSecretRead) {
			t.Errorf("%s: fout %v, verwacht errSecretRead", tc.name, err)
		}
	}
}

func TestFormatSecretList(t *testing.T) {
	msg := translations("nl")
	if got := formatSecretList(nil, msg); got != "geen geheimen\n" {
		t.Errorf("lege lijst: %q", got)
	}
	items := []secrets.SecretMetadata{
		{Name: "demo", CreatedAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)},
		{Name: "langere-naam", CreatedAt: time.Date(2026, 2, 3, 10, 11, 0, 0, time.UTC)},
	}
	want := "NAAM          AANGEMAAKT\n" +
		"demo          2026-01-02 03:04\n" +
		"langere-naam  2026-02-03 10:11\n"
	if got := formatSecretList(items, msg); got != want {
		t.Errorf("tabel:\n%q\nverwacht:\n%q", got, want)
	}
}

func TestSecretValueTextsCoversEveryLine(t *testing.T) {
	got := secretValueTexts([]byte("regel1\r\nregel2"))
	for _, want := range []string{"regel1\r\nregel2", "regel1", "regel2"} {
		found := false
		for _, g := range got {
			found = found || g == want
		}
		if !found {
			t.Errorf("%q ontbreekt in %q", want, got)
		}
	}
}
