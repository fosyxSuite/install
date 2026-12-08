package cli

import (
	"testing"

	"fosyxinstaller/features/hosts"
)

func TestFormatHostChecksAlignsThreeColumns(t *testing.T) {
	checks := []hosts.Check{
		{Name: "versie", Outcome: hosts.OutcomePass, Message: "Proxmox 8.2"},
		{Name: "rechten", Outcome: hosts.OutcomeFail, Message: "mist VM.Allocate", Advice: "geef de rol"},
	}
	want := "CONTROLE  UITKOMST  TOELICHTING\n" +
		"versie    geslaagd  Proxmox 8.2\n" +
		"rechten   mislukt   mist VM.Allocate\n"
	if got := formatHostChecks(checks, hostMessages("nl")); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := formatHostChecks(nil, hostMessages("nl")); got != "CONTROLE  UITKOMST  TOELICHTING\n" {
		t.Errorf("leeg: %q", got)
	}
}

func TestHostCheckAdviceOnlyForFailures(t *testing.T) {
	msg := hostMessages("nl")
	checks := []hosts.Check{
		{Name: "opslag", Outcome: hosts.OutcomeWarn, Message: "weinig ruimte", Advice: "maak ruimte"},
		{Name: "rechten", Outcome: hosts.OutcomeFail, Message: "mist VM.Allocate", Advice: "geef de rol"},
		{Name: "netwerk", Outcome: hosts.OutcomeFail, Message: "geen bridge"},
	}
	want := "Wat u kunt doen:\n- rechten: geef de rol\n- netwerk: geen bridge\n"
	if got := hostCheckAdvice(checks, msg); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := hostCheckAdvice(checks[:1], msg); got != "" {
		t.Errorf("waarschuwing geeft advies: %q", got)
	}
}

func TestWithHostCheckExamplesOnlyTouchesHostCheck(t *testing.T) {
	base := commands()
	table := withHostCheckExamples(base)
	for i, c := range table {
		extra := len(c.examples) - len(base[i].examples)
		if c.name == "host check" && extra != 2 || c.name != "host check" && extra != 0 {
			t.Errorf("%s: %d extra voorbeelden", c.name, extra)
		}
	}
}
