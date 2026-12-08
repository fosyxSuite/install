package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const terminalInstallJSON = `{"host":"pve.lan","storage":"local-lvm","bridge":"vmbr0","dhcp":true,"name":"fosyx","domain":"example.org","admin":{"username":"beheerder","password_ref":"env:FOSYX_ADMIN_PASSWORD"}}`

// stubTerminal vervangt de terminaldetectie voor de duur van de test.
func stubTerminal(t *testing.T, yes bool) {
	t.Helper()
	old := isTerminalFile
	isTerminalFile = func(*os.File) bool { return yes }
	t.Cleanup(func() { isTerminalFile = old })
}

func terminalSetup(t *testing.T) (cfgPath string, stdin *os.File) {
	t.Helper()
	trustEnv(t)
	t.Setenv("FOSYX_ADMIN_PASSWORD", "pw-terminal-1")
	cfgPath = filepath.Join(t.TempDir(), "install.json")
	if err := os.WriteFile(cfgPath, []byte(terminalInstallJSON), 0o600); err != nil {
		t.Fatal(err)
	}
	stdin, err := os.CreateTemp(t.TempDir(), "stdin")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { stdin.Close() })
	return cfgPath, stdin
}

func TestYesAndNonInteractiveRunWithoutWaitingEvenOnATerminal(t *testing.T) {
	for _, flagArg := range []string{"--yes", "--non-interactive"} {
		cfg, stdin := terminalSetup(t)
		stubTerminal(t, true)
		code, _, errs := trustRun(stdin, "--adapter", "fake", "install", "--config", cfg, flagArg)
		if code != 0 || errs != "" {
			t.Errorf("%s: code %d, stderr %q", flagArg, code, errs)
		}
	}
}

func TestFirstInstallWithoutConfirmationAndWithoutTerminalIsExit2(t *testing.T) {
	cfg, stdin := terminalSetup(t)
	stubTerminal(t, false)
	code, out, errs := trustRun(stdin, "--adapter", "fake", "install", "--config", cfg)
	if code != 2 || out != "" || !strings.Contains(errs, "--yes") || !strings.Contains(errs, "--non-interactive") {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errs)
	}
	if _, err := os.Stat(filepath.Join(os.Getenv("DATA_DIR"), "fake-host.json")); err == nil {
		t.Error("er is toch iets geïnstalleerd")
	}
}

func TestFirstInstallWithoutFlagOnATerminalRunsWithoutAsking(t *testing.T) {
	cfg, stdin := terminalSetup(t)
	stubTerminal(t, true)
	if code, _, errs := trustRun(stdin, "--adapter", "fake", "install", "--config", cfg); code != 0 {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
}

func TestTTYFileRejectsFilesPipesAndDevNull(t *testing.T) {
	devnull, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer devnull.Close()
	empty, err := os.CreateTemp(t.TempDir(), "leeg")
	if err != nil {
		t.Fatal(err)
	}
	defer empty.Close()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	for name, f := range map[string]*os.File{"/dev/null": devnull, "leeg bestand": empty, "pipe": r} {
		if ttyFile(f) {
			t.Errorf("%s hoort geen terminal te zijn", name)
		}
		if isTerminal(f) {
			t.Errorf("isTerminal(%s) hoort onwaar te zijn", name)
		}
	}
	if isTerminal(strings.NewReader("")) {
		t.Error("een reader zonder bestand is geen terminal")
	}
}
