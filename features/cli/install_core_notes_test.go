package cli

import (
	"strings"
	"testing"

	"fosyxinstaller/features/installer"
)

func TestCoreURLUsesIP(t *testing.T) {
	cases := []struct {
		cfg  installConfig
		want string
	}{
		{installConfig{Name: "fosyx", Domain: "10.0.0.5"}, "https://10.0.0.5"},
		{installConfig{Name: "fosyx", Domain: " 10.0.0.5 "}, "https://10.0.0.5"},
		{installConfig{Name: "fosyx", Domain: "::1"}, "https://[::1]"},
		{installConfig{Name: "fosyx", IP: "192.168.1.50/24"}, "https://192.168.1.50"},
		{installConfig{Name: "fosyx", Domain: "example.org", IP: "192.168.1.50"}, "https://fosyx.example.org"},
	}
	for _, tc := range cases {
		if got := coreURL(tc.cfg); got != tc.want {
			t.Errorf("%+v: %q, wil %q", tc.cfg, got, tc.want)
		}
	}
}

func TestFormatInstallSuccessShowsModulesTextOnlyWithCoreStep(t *testing.T) {
	msg := translations("nl")
	withCore := installer.RunResult{Steps: []installer.StepResult{{Name: installer.StepCore, Status: "done"}}}
	got := formatInstallSuccess(withCore, 1, "fosyx", "https://x", msg)
	if !strings.HasSuffix(got, "URL: https://x\n"+coreNotes(msg)+"\n") || !strings.Contains(got, "FosyxLog") {
		t.Errorf("zonder modules-tekst:\n%s", got)
	}
	without := installer.RunResult{Steps: []installer.StepResult{{Name: installer.StepDatabase, Status: "done"}}}
	if strings.Contains(formatInstallSuccess(without, 1, "fosyx", "https://x", msg), "FosyxLog") {
		t.Error("modules-tekst zonder core-stap")
	}
}
