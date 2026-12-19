package cli

import (
	"strings"
	"testing"
)

func TestOutsideCopyLinesAreThreeExactLines(t *testing.T) {
	want := []string{
		"curl -fsSL -o fosyx-installer https://install.fosyx.com/fosyx-installer",
		"chmod +x fosyx-installer",
		"./fosyx-installer",
	}
	l := OutsideCopyLines()
	if len(l) != 3 {
		t.Fatalf("regels %q", l)
	}
	for i := range want {
		if l[i] != want[i] {
			t.Errorf("regel %d: %q", i, l[i])
		}
	}
}

func TestOutsideWebStepsAreNumberedAndNameTheConsole(t *testing.T) {
	steps := OutsideWebSteps()
	all := strings.Join(steps, "\n")
	for _, want := range []string{"https://<proxmox-host>:8006", "Datacenter", "Shell"} {
		if !strings.Contains(all, want) {
			t.Errorf("mist %q in %q", want, all)
		}
	}
	for i, s := range steps {
		if !strings.HasPrefix(s, string(rune('1'+i))+". ") {
			t.Errorf("stap %d niet genummerd: %q", i+1, s)
		}
	}
}

func TestOutsideSSHStepsHaveSSHRootLine(t *testing.T) {
	steps := OutsideSSHSteps()
	if len(steps) < 2 || !strings.Contains(steps[0], "ssh root@<proxmox-host>") || !strings.HasPrefix(steps[0], "1. ") {
		t.Fatalf("stappen %q", steps)
	}
}

func TestFormatOutsideInstructionsPutsCopyLinesOnSeparateLinesWithoutPlaceholders(t *testing.T) {
	text := FormatOutsideInstructions()
	lines := strings.Split(text, "\n")
	for _, c := range OutsideCopyLines() {
		found := false
		for _, ln := range lines {
			if ln == c {
				found = true
			}
		}
		if !found {
			t.Errorf("regel %q staat niet op een eigen regel in %q", c, text)
		}
	}
	if strings.Contains(text, "OutsideCopyLines") || !strings.HasSuffix(text, "\n") || !strings.Contains(text, "Via SSH") {
		t.Errorf("tekst %q", text)
	}
}

func TestOutsideInstructionsDocHasStepsAndThreeLines(t *testing.T) {
	d := OutsideInstructionsDoc()
	regels, _ := d["regels"].([]string)
	stappen, _ := d["stappen"].(map[string]any)
	if d["status"] != "instructions" || len(regels) != 3 || stappen["webinterface"] == nil || stappen["ssh"] == nil {
		t.Fatalf("doc %v", d)
	}
}

func TestOutsideAnswerAcceptsOnlyYesNo(t *testing.T) {
	cases := map[string][2]bool{"yes\n": {true, true}, " NO \r\n": {false, true}, "": {false, false}, "misschien": {false, false}}
	for in, want := range cases {
		y, ok := OutsideAnswer(in)
		if y != want[0] || ok != want[1] {
			t.Errorf("%q → %v %v", in, y, ok)
		}
	}
}
