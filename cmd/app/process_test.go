package main

import (
	"bytes"
	"errors"
	"os"
	osexec "os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// goTool geeft "go" van het PATH, anders de go-binary uit GOROOT.
func goTool() string {
	if p, err := osexec.LookPath("go"); err == nil {
		return p
	}
	name := "go"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return filepath.Join(runtime.GOROOT(), "bin", name)
}

func TestAppProcess(t *testing.T) {
	name := "app"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	app := filepath.Join(t.TempDir(), name)
	build := osexec.Command(goTool(), "build", "-ldflags=-X main.version=0.1.0-dev", "-o", app, ".")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("app bouwen: %v\n%s", err, output)
	}

	for _, tc := range []struct {
		name     string
		lang     string
		args     []string
		commands string
		usage    string
		examples string
		example  string
		dsn      string
		stdout   string
		stderr   string
		exitCode int
	}{
		{name: "help", args: []string{"help"}, commands: "Commando's", examples: "Voorbeelden", example: "app version --json"},
		{name: "-h", args: []string{"-h"}, commands: "Commando's", examples: "Voorbeelden", example: "app version --json"},
		{name: "zonder argumenten", commands: "Commando's", examples: "Voorbeelden", example: "app version --json"},
		{name: "Engelse help", lang: "en", args: []string{"help"}, commands: "Commands", examples: "Examples", example: "app version --json"},
		{name: "Nederlandse terugval", lang: "fr", args: []string{"help"}, commands: "Commando's", examples: "Voorbeelden", example: "app version --json"},
		{name: "version", args: []string{"version"}, stdout: "app version 0.1.0-dev\n"},
		{name: "version --json", args: []string{"version", "--json"}, stdout: "{\"version\":\"0.1.0-dev\"}\n"},
		{name: "status", args: []string{"status"}, stdout: "geen installaties\n"},
		{name: "status --json", args: []string{"status", "--json"}, stdout: "{\"installaties\":[]}\n"},
		{
			name: "status met ongeldige DSN", args: []string{"status"}, dsn: "postgres://localhost/app",
			stderr: "ongeldige DB_DSN. Gebruik sqlite:<pad> met een bestandspad\n", exitCode: 1,
		},
		{name: "onbekend", args: []string{"onbekend"}, stderr: "onbekend commando \"onbekend\"\nZie 'app help'.\n", exitCode: 2},
		{name: "help --help", args: []string{"help", "--help"}, usage: "app help", examples: "Voorbeelden", example: "app help"},
		{name: "version --help", args: []string{"version", "--help"}, usage: "app version [--json]", examples: "Voorbeelden", example: "app version --json"},
		{name: "status --help", args: []string{"status", "--help"}, usage: "app status [--json]", examples: "Voorbeelden", example: "app status --json"},
		{
			name: "host check --help", args: []string{"host", "check", "--help"},
			usage:    "app [--adapter fake|real] [--scenario NAAM|BESTAND] [--json] host check [opties] NAAM",
			examples: "Voorbeelden", example: "app --adapter fake host check demo",
		},
		{
			name: "config validate --help", args: []string{"config", "validate", "--help"},
			usage:    "app config validate --config PAD|- [opties] [--json]",
			examples: "Voorbeelden", example: "app config validate --config install.json",
		},
		{
			name: "config show --help", args: []string{"config", "show", "--help"},
			usage:    "app config show --config PAD|- [opties] [--json]",
			examples: "Voorbeelden", example: "app config show --config install.json --json",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cmd := osexec.Command(app, tc.args...)
			cmd.Env = append(os.Environ(), "APP_LANG="+tc.lang, "FOSYX_PVE_TOKEN=", "DB_DSN="+tc.dsn, "DATA_DIR="+t.TempDir())
			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			if err := cmd.Run(); err != nil {
				var exitErr *osexec.ExitError
				if !errors.As(err, &exitErr) {
					t.Fatalf("app starten: %v", err)
				}
			}
			code := cmd.ProcessState.ExitCode()
			if tc.exitCode != 0 {
				t.Logf("stdout: %d bytes", stdout.Len())
				t.Logf("stderr: %q", stderr.String())
				t.Logf("procesexitcode: %d", code)
			}
			if code != tc.exitCode || stderr.String() != tc.stderr {
				t.Fatalf("procesexitcode %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
			}
			if tc.examples == "" {
				if stdout.String() != tc.stdout {
					t.Errorf("stdout %q, verwacht %q", stdout.String(), tc.stdout)
				}
				return
			}

			before, examples, found := strings.Cut(stdout.String(), "\n"+tc.examples+":\n")
			if !found || !slices.Contains(strings.Split(examples, "\n"), tc.example) {
				t.Fatalf("voorbeeldregel %q ontbreekt onder %q:\n%s", tc.example, tc.examples, stdout.String())
			}
			if tc.usage != "" && !strings.Contains(before, "\nGebruik:\n  "+tc.usage+"\n") {
				t.Errorf("gebruiksregel %q ontbreekt:\n%s", tc.usage, before)
			}
			if tc.commands != "" {
				_, list, found := strings.Cut(before, "\n"+tc.commands+":\n")
				if !found {
					t.Fatalf("commandolijst %q ontbreekt:\n%s", tc.commands, before)
				}
				for _, command := range []string{"help", "version", "status", "host check", "config validate", "config show"} {
					if !strings.Contains("\n"+list, "\n  "+command+" ") {
						t.Errorf("commando %q ontbreekt in de lijst:\n%s", command, list)
					}
				}
			}
		})
	}
}
