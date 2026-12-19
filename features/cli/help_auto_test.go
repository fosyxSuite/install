package cli

import (
	"bytes"
	"strings"
	"testing"
)

func runHelpCLI(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var o, e bytes.Buffer
	code := RunWithInput(args, strings.NewReader(""), &o, &e, "test")
	return code, o.String(), e.String()
}

func TestHelpGoesToStdoutWithExitZero(t *testing.T) {
	for _, flag := range []string{"--help", "-h"} {
		code, out, errs := runHelpCLI(t, flag)
		if code != 0 || errs != "" || out == "" {
			t.Fatalf("%s: code %d, stderr %q", flag, code, errs)
		}
	}
}

func TestHelpListsAllParametersAndModes(t *testing.T) {
	_, out, _ := runHelpCLI(t, "--help")
	for _, want := range []string{
		"--yes", "--mode", "local", "instructions", "debian", "ssh",
		"--ssh user@host[:poort]", "--ssh-password-file PAD", "--ssh-password-stdin", "--json", "--help",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("help mist %q", want)
		}
	}
}

func TestHelpHasCopyableExamplesWithHeaders(t *testing.T) {
	_, out, _ := runHelpCLI(t, "-h")
	for _, want := range []string{
		"Op een Proxmox-host", "./fosyx-installer --yes --mode local",
		"Op een kale Debian 13", "./fosyx-installer --yes --mode debian",
		"Op afstand via SSH, met wachtwoordbestand",
		"--yes --mode ssh --ssh root@192.0.2.10:22 --ssh-password-file /pad/naar/bestand",
		"--ssh-password-stdin",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("voorbeeld mist %q", want)
		}
	}
}

func TestHelpStatesRulesExitCodesAndIPv4Only(t *testing.T) {
	_, out, _ := runHelpCLI(t, "--help")
	for _, want := range []string{
		"nooit als gewone vlagwaarde", "machineleesbare", "0  gelukt", "1  mislukt", "2  ontbrekende of ongeldige parameter",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("help mist %q", want)
		}
	}
	if strings.Contains(out, "::") || strings.Contains(strings.ToLower(out), "geheim") {
		t.Errorf("help noemt IPv6 of een wachtwoord")
	}
}

func TestHelpWithAutomationFlagsStillOnlyHelp(t *testing.T) {
	code, out, errs := runHelpCLI(t, "--yes", "--mode", "ssh", "--help")
	if code != 0 || errs != "" || !strings.Contains(out, "Exitcodes") {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
}

func TestParseAutoArgsValid(t *testing.T) {
	cases := []struct {
		args []string
		want autoArgs
	}{
		{[]string{"--yes", "--mode", "local"}, autoArgs{Yes: true, Mode: "local"}},
		{[]string{"--yes", "--mode=debian", "--json"}, autoArgs{Yes: true, Mode: "debian", JSON: true}},
		{[]string{"--yes", "--mode", "ssh", "--ssh", "root@192.0.2.10:22", "--ssh-password-file", "/p"},
			autoArgs{Yes: true, Mode: "ssh", SSH: "root@192.0.2.10:22", PasswordFile: "/p"}},
		{[]string{"--mode", "ssh", "--ssh", "root@192.0.2.10", "--ssh-password-stdin"},
			autoArgs{Mode: "ssh", SSH: "root@192.0.2.10", PasswordStdin: true}},
	}
	for _, c := range cases {
		got, err := parseAutoArgs(c.args)
		if err != nil || got != c.want {
			t.Errorf("%v: got %+v, %v", c.args, got, err)
		}
	}
}

func TestParseAutoArgsMissingOrInvalid(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"--yes"}, "--mode"},
		{[]string{"--yes", "--mode", "ssh"}, "--ssh"},
		{[]string{"--yes", "--mode", "ssh", "--ssh", "root@192.0.2.10"}, "--ssh-password-file"},
		{[]string{"--yes", "--mode", "ssh", "--ssh", "root@192.0.2.10", "--ssh-password-file", "/p", "--ssh-password-stdin"}, "--ssh-password"},
		{[]string{"--yes", "--mode", "foo"}, "local|instructions|debian|ssh"},
		{[]string{"--yes", "--mode", "local", "--bogus"}, "--bogus"},
		{[]string{"--yes", "--mode"}, "--mode"},
	}
	for _, c := range cases {
		_, err := parseAutoArgs(c.args)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%v: fout %v, wil %q", c.args, err, c.want)
		}
	}
}

func TestPasswordAsFlagValueIsRefusedWithoutEcho(t *testing.T) {
	for _, args := range [][]string{
		{"--yes", "--mode", "ssh", "--ssh", "root@192.0.2.10", "--ssh-password", "S3cretWaarde"},
		{"--yes", "--ssh-password=S3cretWaarde"},
	} {
		code, out, errs := runHelpCLI(t, args...)
		if code != 2 || strings.Contains(out+errs, "S3cretWaarde") ||
			!strings.Contains(errs, "--ssh-password-file") || !strings.Contains(errs, "--ssh-password-stdin") {
			t.Errorf("%v: code %d, stderr %q", args, code, errs)
		}
	}
}

func TestMissingParameterExitsTwoNamingItAndPointingToHelp(t *testing.T) {
	code, out, errs := runHelpCLI(t, "--yes", "--mode", "ssh")
	if code != 2 || out != "" || !strings.Contains(errs, "--ssh") || !strings.Contains(errs, "--help") {
		t.Errorf("code %d, stdout %q, stderr %q", code, out, errs)
	}
}

func TestInvalidModeAndUnknownParameterExitTwo(t *testing.T) {
	code, _, errs := runHelpCLI(t, "--yes", "--mode", "cloud")
	if code != 2 || !strings.Contains(errs, "local|instructions|debian|ssh") {
		t.Errorf("mode: code %d, %q", code, errs)
	}
	code, _, errs = runHelpCLI(t, "--yes", "--bogus")
	if code != 2 || !strings.Contains(errs, "--help") {
		t.Errorf("onbekend: code %d, %q", code, errs)
	}
}

func TestNoArgumentsStartsWizardNotHelp(t *testing.T) {
	_, out, _ := runHelpCLI(t)
	if strings.Contains(out, "Exitcodes:") {
		t.Errorf("zonder parameters hoort de wizard te starten, niet de helptekst")
	}
}

func TestAutoWithoutYesNamesYes(t *testing.T) {
	code, _, errs := runHelpCLI(t, "--mode", "local")
	if code != 2 || !strings.Contains(errs, "--yes") {
		t.Errorf("code %d, stderr %q", code, errs)
	}
}

func TestAutoNeverAsksQuestionsWithClosedStdin(t *testing.T) {
	_, out, _ := runHelpCLI(t, "--yes", "--mode", "instructions")
	if strings.Contains(out, "(yes/no)") {
		t.Errorf("er is een vraag gesteld: %q", out)
	}
}
