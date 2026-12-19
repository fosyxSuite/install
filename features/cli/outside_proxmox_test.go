package cli

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Bestaande tests gaan uit van een Proxmox-shell (geen vraag vooraf); de tests hieronder zetten dat om.
func init() { onProxmoxShell = func() bool { return true } }

func outsideEnv(t *testing.T, proxmox, terminal bool) {
	t.Helper()
	wizardEnv(t, terminal)
	old := onProxmoxShell
	onProxmoxShell = func() bool { return proxmox }
	t.Cleanup(func() { onProxmoxShell = old })
}

func TestOutsideFirstQuestionIsExactAndYesShowsInstructionsExit0(t *testing.T) {
	outsideEnv(t, false, true)
	code, stdout, stderr := trustRun(strings.NewReader("yes\n"), "--adapter", "fake", "wizard")
	if code != 0 || stderr != "" || !strings.HasPrefix(stdout, "Installeren op een bestaande Proxmox-host? (yes/no)") {
		t.Fatalf("code %d stdout %q stderr %q", code, stdout, stderr)
	}
	for _, want := range []string{"https://<proxmox-host>:8006", "ssh root@<proxmox-host>", "\ncurl -fsSL -o fosyx-installer https://install.fosyx.com/fosyx-installer\n", "\nchmod +x fosyx-installer\n", "\n./fosyx-installer\n"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("mist %q", want)
		}
	}
	if strings.Contains(stdout, "OutsideCopyLines") {
		t.Errorf("ruwe naam in uitvoer: %q", stdout)
	}
}

func TestOutsidePipedYesAsksExactFirstLineThenInstructions(t *testing.T) {
	outsideEnv(t, false, false)
	code, stdout, stderr := trustRun(strings.NewReader("yes\n"), "wizard")
	first := strings.SplitN(stdout, "\n", 2)[0]
	if code != 0 || stderr != "" || first != OutsideProxmoxPrompt || !strings.Contains(stdout, "ssh root@<proxmox-host>") {
		t.Fatalf("code %d stdout %q stderr %q", code, stdout, stderr)
	}
}

func TestOutsidePipedNoShowsNoInstructions(t *testing.T) {
	outsideEnv(t, false, false)
	_, stdout, stderr := trustRun(strings.NewReader("no\n"), "wizard")
	for _, bad := range []string{"Installeren op een bestaande Proxmox-host:", "ssh root@", "chmod +x", "Kopieer deze regels"} {
		if strings.Contains(stdout, bad) {
			t.Errorf("instructietekst %q in %q", bad, stdout)
		}
	}
	if !strings.HasPrefix(stdout, OutsideProxmoxPrompt+"\n") {
		t.Errorf("stdout %q", stdout)
	}
	if strings.Contains(stderr, "terminal nodig") || strings.Contains(stdout, "terminal nodig") {
		t.Errorf("terminalmelding na no: %q %q", stdout, stderr)
	}
}

func TestOutsidePipedMaybeAsksAgainWithoutInstructionsThenEOFIsExit2(t *testing.T) {
	outsideEnv(t, false, false)
	code, stdout, stderr := trustRun(strings.NewReader("maybe\n"), "wizard")
	if code != 2 || strings.Count(stdout, OutsideAnswerHint) != 1 || strings.Count(stdout, "(yes/no)") != 1 ||
		strings.Contains(stdout, "ssh root@") || !strings.Contains(stderr, "ssh root@<proxmox-host>") {
		t.Fatalf("code %d stdout %q stderr %q", code, stdout, stderr)
	}
}

func TestOutsideInvalidAnswerAsksAgain(t *testing.T) {
	outsideEnv(t, false, true)
	_, stdout, _ := trustRun(strings.NewReader("\nmisschien\nyes\n"), "--adapter", "fake", "wizard")
	if strings.Count(stdout, "Antwoord yes of no") != 2 || strings.Count(stdout, "(yes/no)") != 3 {
		t.Fatalf("stdout %q", stdout)
	}
}

// Hersteld: na no buiten Proxmox volgt nu het SSH-pad (geen Debian 13 -> verbinden met een Debian 13-host) in plaats van de oude wizard.
func TestOutsideNoContinuesWithRemotePathWithoutInstructions(t *testing.T) {
	outsideEnv(t, false, true)
	p := filepath.Join(t.TempDir(), "os-release")
	if err := os.WriteFile(p, []byte("ID=ubuntu\nVERSION_ID=\"24.04\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	old := osReleasePath
	osReleasePath = p
	t.Cleanup(func() { osReleasePath = old })
	code, stdout, _ := trustRun(strings.NewReader("no\n"), "--adapter", "fake", "wizard")
	if code != 2 || strings.Contains(stdout, "ssh root@") || strings.Contains(stdout, "chmod +x") {
		t.Fatalf("code %d stdout %q", code, stdout)
	}
	if !strings.Contains(stdout, "Debian 13") || !strings.Contains(stdout, remoteAskConn) {
		t.Fatalf("SSH-pad niet gestart: %q", stdout)
	}
}

func TestOutsideEmptyStdinAsksFirstQuestionShowsInstructionsOnStderrExit2(t *testing.T) {
	outsideEnv(t, false, false)
	code, stdout, stderr := trustRun(strings.NewReader(""), "wizard")
	if code != 2 || stdout != OutsideProxmoxPrompt+"\n" || strings.Contains(stderr, "(yes/no)") || !strings.Contains(stderr, "ssh root@<proxmox-host>") {
		t.Fatalf("code %d stdout %q stderr %q", code, stdout, stderr)
	}
}

func TestOutsideJSONYesGivesOneDocumentWithoutSecrets(t *testing.T) {
	outsideEnv(t, false, true)
	code, stdout, _ := trustRun(strings.NewReader("yes\n"), "--json", "--adapter", "fake", "wizard")
	var doc map[string]any
	if code != 0 || json.Unmarshal([]byte(stdout), &doc) != nil {
		t.Fatalf("code %d stdout %q", code, stdout)
	}
	if regels, _ := doc["regels"].([]any); len(regels) != 3 {
		t.Fatalf("doc %v", doc)
	}
	if strings.Contains(strings.ToLower(stdout), "wachtwoord") || strings.Contains(strings.ToLower(stdout), "password") {
		t.Fatalf("geheim in %q", stdout)
	}
}

func TestInsideProxmoxShellAsksNoOutsideQuestion(t *testing.T) {
	outsideEnv(t, true, true)
	_, stdout, _ := trustRun(strings.NewReader(wizardDefaultsInput+"\nnee\n"), "--adapter", "fake", "wizard")
	if strings.Contains(stdout, OutsideProxmoxPrompt) {
		t.Fatalf("vraag getoond in Proxmox-shell: %q", stdout)
	}
}

func TestReadRawLineDoesNotConsumeMoreThanOneLine(t *testing.T) {
	r := strings.NewReader("no\nrest\n")
	line, err := readRawLine(r)
	rest, _ := io.ReadAll(r)
	if err != nil || line != "no" || string(rest) != "rest\n" {
		t.Fatalf("%q %v %q", line, err, rest)
	}
}
