package cli

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fosyxinstaller/features/adapters"
)

func trustEnv(t *testing.T) {
	t.Helper()
	t.Setenv("DATA_DIR", t.TempDir())
	t.Setenv("DB_DSN", "")
	t.Setenv("APP_LANG", "nl")
	t.Setenv(adapters.EnvAdapter, "")
	t.Setenv(adapters.EnvScenario, "")
}

func fakeTerminal(t *testing.T, yes bool) {
	t.Helper()
	old := trustIsTerminal
	trustIsTerminal = func(io.Reader) bool { return yes }
	t.Cleanup(func() { trustIsTerminal = old })
}

func trustRun(stdin io.Reader, args ...string) (int, string, string) {
	var stdout, stderr bytes.Buffer
	code := RunWithInput(args, stdin, &stdout, &stderr, "test")
	return code, stdout.String(), stderr.String()
}

func TestTrustInTerminalAsksAndSavesAfterYes(t *testing.T) {
	trustEnv(t)
	fakeTerminal(t, true)
	code, stdout, stderr := trustRun(strings.NewReader("ja\n"), "--adapter", "fake", "host", "trust", "pve1")
	if code != 0 || !strings.Contains(stdout, adapters.FakeFingerprint) {
		t.Fatalf("code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	code, _, stderr = trustRun(strings.NewReader(""), "--adapter", "fake", "--scenario", "sleutel-gewijzigd",
		"host", "trust", "pve1", "--hostkey-fingerprint", adapters.ChangedFingerprint)
	if code != 1 || !strings.Contains(stderr, adapters.FakeFingerprint) {
		t.Errorf("bewaarde sleutel moest blijven gelden: code %d, stderr %q", code, stderr)
	}
}

func TestTrustDeclinedSavesNothing(t *testing.T) {
	trustEnv(t)
	fakeTerminal(t, true)
	if code, _, _ := trustRun(strings.NewReader("nee\n"), "--adapter", "fake", "host", "trust", "pve1"); code != 1 {
		t.Fatalf("code %d, wil 1", code)
	}
	code, _, stderr := trustRun(strings.NewReader(""), "--adapter", "fake", "--scenario", "sleutel-gewijzigd",
		"host", "trust", "pve1", "--hostkey-fingerprint", adapters.ChangedFingerprint)
	if code != 0 {
		t.Errorf("na 'nee' mag niets bewaard zijn: code %d, stderr %q", code, stderr)
	}
}

func TestTrustWithoutFlagAndTerminalNeedsFingerprint(t *testing.T) {
	trustEnv(t)
	null, err := os.Open(os.DevNull)
	if err != nil {
		t.Skip(err)
	}
	defer null.Close()
	code, _, stderr := trustRun(null, "host", "trust", "pve1")
	if code != 2 || !strings.Contains(stderr, "--hostkey-fingerprint") {
		t.Errorf("code %d, stderr %q", code, stderr)
	}
	// Met de standaardadapter (real) en zonder token: toch exit 2, vóór er een adapter komt.
	if code, _, _ := trustRun(strings.NewReader(""), "host", "trust", "pve1"); code != 2 {
		t.Errorf("pijp: code %d, wil 2", code)
	}
}

func TestIsTrustTerminalRejectsDevNullAndPipes(t *testing.T) {
	null, err := os.Open(os.DevNull)
	if err != nil {
		t.Skip(err)
	}
	defer null.Close()
	if isTrustTerminal(null) || isTrustTerminal(strings.NewReader("")) {
		t.Error("/dev/null en een lezer zijn geen terminal")
	}
}

func TestTrustWithMatchingFlagTrusts(t *testing.T) {
	trustEnv(t)
	file := filepath.Join(t.TempDir(), "sc.json")
	if err := os.WriteFile(file, []byte(`{"host_key":"SHA256:juist"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := trustRun(strings.NewReader(""), "--adapter", "fake", "--scenario", file,
		"host", "trust", "pve1", "--hostkey-fingerprint", "SHA256:juist")
	if code != 0 || !strings.Contains(stdout, "SHA256:juist") {
		t.Errorf("code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

func TestTrustWithWrongFlagIsRefused(t *testing.T) {
	trustEnv(t)
	code, _, stderr := trustRun(strings.NewReader(""), "--adapter", "fake",
		"host", "trust", "pve1", "--hostkey-fingerprint", "SHA256:onjuist")
	if code != 1 || !strings.Contains(stderr, adapters.FakeFingerprint) {
		t.Errorf("code %d, stderr %q", code, stderr)
	}
}

func TestTrustChangedKeyIsRefusedWithWarning(t *testing.T) {
	trustEnv(t)
	if code, _, e := trustRun(strings.NewReader(""), "--adapter", "fake", "host", "trust", "pve1",
		"--hostkey-fingerprint", adapters.FakeFingerprint); code != 0 {
		t.Fatalf("eerste vertrouwen: code %d, %q", code, e)
	}
	code, _, stderr := trustRun(strings.NewReader(""), "--adapter", "fake", "--scenario", "sleutel-gewijzigd",
		"host", "trust", "pve1", "--hostkey-fingerprint", adapters.ChangedFingerprint)
	if code != 1 || !strings.Contains(stderr, adapters.ChangedFingerprint) || !strings.Contains(stderr, adapters.FakeFingerprint) {
		t.Errorf("code %d, stderr %q", code, stderr)
	}
}

func TestTrustIsRegisteredNextToHostCommands(t *testing.T) {
	found := map[string]bool{}
	for _, c := range commands() {
		found[c.name] = true
	}
	for _, name := range []string{"host trust", "host add", "host list", "host remove", "host check"} {
		if !found[name] {
			t.Errorf("commando %q ontbreekt", name)
		}
	}
}
