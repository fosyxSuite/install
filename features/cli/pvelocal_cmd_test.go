package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fosyxinstaller/platform"
)

func gateSetup(t *testing.T, osRelease string, root bool) (*bytes.Buffer, *bytes.Buffer, output, *int) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "os-release")
	if err := os.WriteFile(p, []byte(osRelease), 0o644); err != nil {
		t.Fatal(err)
	}
	oldP, oldR, oldH := osReleasePath, isRoot, headlessRun
	t.Cleanup(func() { osReleasePath, isRoot, headlessRun = oldP, oldR, oldH })
	osReleasePath, isRoot = p, func() bool { return root }
	calls := 0
	headlessRun = func(output) int { calls++; return 0 }
	var o, e bytes.Buffer
	out := output{stdout: &o, stderr: &e, msg: translations(pickLanguage("")), redact: platform.NewRedactor("")}
	return &o, &e, out, &calls
}

const trixie = "ID=debian\nVERSION_ID=\"13\"\nVERSION_CODENAME=trixie\n"

func TestGateYesStartsHeadlessInstall(t *testing.T) {
	o, _, out, calls := gateSetup(t, trixie, true)
	code, proceed := runLocalDebianGate(strings.NewReader("yes\n"), out)
	if code != 0 || proceed || *calls != 1 || !strings.Contains(o.String(), LocalInstallPrompt) {
		t.Fatalf("code=%d proceed=%v calls=%d out=%q", code, proceed, *calls, o.String())
	}
}

func TestGateNoChangesNothingAndExitsZero(t *testing.T) {
	_, _, out, calls := gateSetup(t, trixie, true)
	code, proceed := runLocalDebianGate(strings.NewReader("no\n"), out)
	if code != 0 || proceed || *calls != 0 {
		t.Fatalf("code=%d proceed=%v calls=%d", code, proceed, *calls)
	}
}

func TestGateWithoutRootSaysRootNeededExitOne(t *testing.T) {
	_, e, out, calls := gateSetup(t, trixie, false)
	code, proceed := runLocalDebianGate(strings.NewReader("yes\n"), out)
	if code != 1 || proceed || *calls != 0 || !strings.Contains(strings.ToLower(e.String()), "root") {
		t.Fatalf("code=%d err=%q calls=%d", code, e.String(), *calls)
	}
}

func TestGateOnOtherSystemFallsThroughToSSHPath(t *testing.T) {
	o, _, out, calls := gateSetup(t, "ID=ubuntu\nVERSION_ID=\"24.04\"\n", true)
	code, proceed := runLocalDebianGate(strings.NewReader("yes\n"), out)
	if code != 0 || !proceed || *calls != 0 || o.Len() != 0 {
		t.Fatalf("code=%d proceed=%v calls=%d out=%q", code, proceed, *calls, o.String())
	}
}

func TestHeadlessFlags(t *testing.T) {
	if h, r := headlessFlags([]string{"--resume"}); h || !r {
		t.Fatal("resume")
	}
	if h, r := headlessFlags([]string{"--headless"}); !h || r {
		t.Fatal("headless")
	}
}
