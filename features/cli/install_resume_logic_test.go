package cli

import (
	"strings"
	"testing"

	"fosyxinstaller/features/installer"
)

func TestChooseInstallMode(t *testing.T) {
	for _, tc := range []struct {
		hasPrev, restart, yes bool
		want                  string
	}{
		{false, false, false, modeNeedsYes},
		{false, false, true, modeFresh},
		{true, false, false, modeResume},
		{true, false, true, modeResume},
		{true, true, true, modeRestart},
		{true, true, false, modeConfirmRestart},
		{false, true, true, modeFresh},
		{false, true, false, modeNeedsYes},
	} {
		if got := chooseInstallMode(tc.hasPrev, tc.restart, tc.yes); got != tc.want {
			t.Errorf("prev=%v restart=%v yes=%v: %q, wil %q", tc.hasPrev, tc.restart, tc.yes, got, tc.want)
		}
	}
}

func TestCoreURL(t *testing.T) {
	if got := coreURL(installConfig{Name: "fosyx", Domain: "example.org"}); got != "https://fosyx.example.org" {
		t.Errorf("url = %q", got)
	}
	if got := coreURL(installConfig{Name: " Core ", Domain: " Example.org "}); got != "https://Core.Example.org" {
		t.Errorf("getrimd = %q", got)
	}
	if got := coreURL(installConfig{Name: "fosyx"}); got != "https://fosyx" {
		t.Errorf("zonder domein = %q", got)
	}
}

func TestFormatInstallSuccess(t *testing.T) {
	msg := translations("nl")
	const url = "https://fosyx.example.org"
	steps := func(statuses ...string) installer.RunResult {
		names := []string{installer.StepCreateContainer, installer.StepStartContainer, installer.StepDatabase}
		var res installer.RunResult
		for i, s := range statuses {
			res.Steps = append(res.Steps, installer.StepResult{Name: names[i], Status: s})
		}
		return res
	}

	got := formatInstallSuccess(steps("already_done", "already_done", "done"), 100, "fosyx", url, msg)
	want := "- container aanmaken: overgeslagen (al klaar)\n" +
		"- container starten: overgeslagen (al klaar)\n" +
		"- database inrichten: uitgevoerd\n" +
		"Fosyx Core is geïnstalleerd in container fosyx.\n" +
		"URL: https://fosyx.example.org\n"
	if got != want {
		t.Errorf("hervat:\n%q\nverwacht\n%q", got, want)
	}

	got = formatInstallSuccess(steps("already_done", "already_done", "already_done"), 100, "fosyx", url, msg)
	if !strings.Contains(got, "Fosyx Core is al geïnstalleerd en gezond.\nURL: "+url+"\n") || strings.Contains(got, "is geïnstalleerd in container") {
		t.Errorf("al klaar:\n%s", got)
	}
	if !strings.HasSuffix(got, "\n") || strings.HasSuffix(got, "\n\n") {
		t.Errorf("moet met precies één nieuwe regel eindigen: %q", got)
	}

	en := formatInstallSuccess(steps("done", "done", "done"), 100, "fosyx", url, translations("en"))
	if !strings.Contains(en, "installed in container fosyx.") || strings.Contains(en, "container 100") ||
		!strings.Contains(en, "create container: created") || !strings.Contains(en, "start container: done") || !strings.Contains(en, url) {
		t.Errorf("Engels:\n%s", en)
	}
	unknown := formatInstallSuccess(installer.RunResult{Steps: []installer.StepResult{{Name: "x", Status: "raar"}}}, 1, "n", url, msg)
	if !strings.HasPrefix(unknown, "- x: raar\n") {
		t.Errorf("onbekende stap/status: %q", unknown)
	}
}

func TestFormatInstallSuccessShowsCreatedOnlyForCreateContainer(t *testing.T) {
	msg := translations("nl")
	res := installer.RunResult{Steps: []installer.StepResult{
		{Name: installer.StepCreateContainer, Status: "done"},
		{Name: installer.StepStartContainer, Status: "done"},
		{Name: installer.StepDatabase, Status: "done"},
	}}
	got := formatInstallSuccess(res, 100, "testapp", "https://x", msg)
	for _, want := range []string{
		"- container aanmaken: aangemaakt\n",
		"- container starten: uitgevoerd\n",
		"- database inrichten: uitgevoerd\n",
		"Fosyx Core is geïnstalleerd in container testapp.\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("mist %q in:\n%s", want, got)
		}
	}
	if strings.Contains(got, "container 100") || strings.Contains(got, "(testapp)") {
		t.Errorf("geen VMID of haakjes verwacht:\n%s", got)
	}
}
