package cli

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func wizardEnv(t *testing.T, terminal bool) {
	t.Helper()
	trustEnv(t)
	old := wizardIsTerminal
	wizardIsTerminal = func(io.Reader) bool { return terminal }
	t.Cleanup(func() { wizardIsTerminal = old })
}

// Volgorde van de invoer: host, opslag, bridge, netwerk, naam, domein, beheerder, wachtwoord, opslaan-pad, bevestiging.
const wizardDefaultsInput = "pve1\n\n\n\n\n\n\n\n"

func TestWizardFullRunShowsLoginURL(t *testing.T) {
	wizardEnv(t, true)
	code, stdout, stderr := trustRun(strings.NewReader(wizardDefaultsInput+"\nja\n"), "--adapter", "fake", "wizard")
	if code != 0 || !strings.Contains(stdout, "http") {
		t.Fatalf("code %d stdout %q stderr %q", code, stdout, stderr)
	}
}

func TestWizardDeclineChangesNothing(t *testing.T) {
	wizardEnv(t, true)
	code, stdout, stderr := trustRun(strings.NewReader(wizardDefaultsInput+"\nnee\n"), "--adapter", "fake", "wizard")
	if code != 0 || strings.Contains(stdout, "http://") || strings.Contains(stdout, "https://") {
		t.Fatalf("code %d stdout %q stderr %q", code, stdout, stderr)
	}
	// Hersteld: status meldt "geen installaties" (state.FormatStatusSteps) in plaats van het cijfer 0; beide betekenen: niets geïnstalleerd.
	_, status, _ := trustRun(strings.NewReader(""), "status")
	if !strings.Contains(status, "0") && !strings.Contains(status, "geen installaties") {
		t.Fatalf("status %q", status)
	}
}

func TestWizardSavedConfigHasNoSecret(t *testing.T) {
	wizardEnv(t, true)
	path := filepath.Join(t.TempDir(), "install.json")
	in := "pve1\n\n\n\n\n\n\nGeheimWachtwoord!9\n" + path + "\nnee\n"
	code, stdout, stderr := trustRun(strings.NewReader(in), "--adapter", "fake", "wizard")
	if code != 0 {
		t.Fatalf("code %d stdout %q stderr %q", code, stdout, stderr)
	}
	data, err := os.ReadFile(path)
	if err != nil || strings.Contains(string(data), "GeheimWachtwoord") || !strings.Contains(string(data), "pve1") {
		t.Fatalf("%q %v", data, err)
	}
	if strings.Contains(stdout, "GeheimWachtwoord") || strings.Contains(stderr, "GeheimWachtwoord") {
		t.Fatal("geheim in uitvoer")
	}
}

func TestWizardWithoutTerminalIsExit2(t *testing.T) {
	wizardEnv(t, false)
	code, stdout, stderr := trustRun(strings.NewReader(""), "wizard")
	if code != 2 || stdout != "" || !strings.Contains(stderr, "--yes") {
		t.Fatalf("code %d stdout %q stderr %q", code, stdout, stderr)
	}
}

func TestInstallWithoutInputOnTerminalStartsWizard(t *testing.T) {
	wizardEnv(t, true)
	code, stdout, _ := trustRun(strings.NewReader(wizardDefaultsInput+"\nnee\n"), "--adapter", "fake", "install")
	if code != 0 || !strings.Contains(stdout, "wizard") {
		t.Fatalf("code %d stdout %q", code, stdout)
	}
}
