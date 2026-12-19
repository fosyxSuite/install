package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestRemovedFlagDetected(t *testing.T) {
	cases := []struct {
		in   []string
		want string
		ok   bool
	}{
		{[]string{"--config", "a.json", "--show-admin-password"}, "--show-admin-password", true},
		{[]string{"-show-admin-password=true"}, "--show-admin-password", true},
		{[]string{"--config", "a.json", "--yes"}, "", false},
	}
	for _, c := range cases {
		got, ok := removedFlag(c.in)
		if got != c.want || ok != c.ok {
			t.Errorf("%v: %q %v", c.in, got, ok)
		}
	}
}

func TestRunRejectsShowAdminPasswordWithExit2(t *testing.T) {
	for _, cmd := range []string{"install", "wizard"} {
		var o, e bytes.Buffer
		code := RunWithInput([]string{"--adapter", "fake", cmd, "--show-admin-password"}, strings.NewReader(""), &o, &e, "t")
		if code != 2 || !strings.Contains(e.String(), "onbekende optie: --show-admin-password") || o.Len() != 0 {
			t.Errorf("%s: code %d stdout %q stderr %q", cmd, code, o.String(), e.String())
		}
	}
}

func TestHelpDoesNotMentionRemovedFlag(t *testing.T) {
	var o, e bytes.Buffer
	if code := RunWithInput([]string{"--help"}, strings.NewReader(""), &o, &e, "t"); code != 0 {
		t.Fatalf("code %d", code)
	}
	if strings.Contains(o.String()+e.String(), "show-admin-password") {
		t.Error("help noemt de verwijderde optie")
	}
}
