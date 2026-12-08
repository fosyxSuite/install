package cli

import (
	"strings"
	"testing"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/hosts"
)

func TestParsePreflightArgs(t *testing.T) {
	cases := []struct {
		args []string
		want string
		bad  bool
	}{
		{[]string{"--host", "pve1"}, "pve1", false},
		{[]string{"--host=pve1"}, "pve1", false},
		{nil, "", true},
		{[]string{"--host"}, "", true},
		{[]string{"--host", ""}, "", true},
		{[]string{"--host", "a", "extra"}, "", true},
		{[]string{"--onbekend", "x"}, "", true},
	}
	for _, c := range cases {
		got, err := parsePreflightArgs(c.args)
		if (err != nil) != c.bad || got != c.want {
			t.Errorf("%v: got %q, err %v", c.args, got, err)
		}
	}
}

func TestApplyFakeSystem(t *testing.T) {
	env := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	sc, err := applyFakeSystem(adapters.Scenario{}, env(nil))
	if err != nil || sc.System != nil {
		t.Fatalf("zonder variabelen ongewijzigd: %v %v", sc.System, err)
	}
	sc, err = applyFakeSystem(adapters.Scenario{}, env(map[string]string{EnvFakeMemoryMB: "2048", EnvFakeClockSkewSec: "-30"}))
	if err != nil || sc.System == nil || sc.System.MemoryMB != 2048 || sc.System.ClockSkewSeconds != -30 || sc.System.CPUCores != 4 {
		t.Fatalf("overrides: %+v %v", sc.System, err)
	}
	if _, err = applyFakeSystem(adapters.Scenario{}, env(map[string]string{EnvFakeMemoryMB: "veel"})); err == nil || !strings.Contains(err.Error(), EnvFakeMemoryMB) {
		t.Errorf("fout moet de variabele noemen: %v", err)
	}
	base := adapters.DefaultFakeSystemInfo()
	in := adapters.Scenario{System: &base}
	if _, err = applyFakeSystem(in, env(map[string]string{EnvFakeMemoryMB: "1"})); err != nil || base.MemoryMB != 8192 {
		t.Errorf("invoer is gewijzigd: %d %v", base.MemoryMB, err)
	}
}

func TestFormatPreflightChecksAlignsColumns(t *testing.T) {
	msg := translations("nl")
	got := formatPreflightChecks([]hosts.PreflightCheck{
		{Name: "cpu", Outcome: "ok", Message: "4 kernen beschikbaar"},
		{Name: "geheugen", Outcome: "fout", Message: "nodig: 4096 MB, aanwezig: 2048 MB"},
	}, msg)
	want := "CONTROLE  UITKOMST  TOELICHTING\n" +
		"cpu       ok        4 kernen beschikbaar\n" +
		"geheugen  fout      nodig: 4096 MB, aanwezig: 2048 MB\n"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestToPreflightItemsUsesDutchFieldsAndRedacts(t *testing.T) {
	items := toPreflightItems([]hosts.PreflightCheck{{Name: "cpu", Outcome: "ok", Message: "geheim123"}},
		func(s string) string { return strings.ReplaceAll(s, "geheim123", "***") })
	if len(items) != 1 || items[0].Naam != "cpu" || items[0].Uitkomst != "ok" || items[0].Toelichting != "***" {
		t.Errorf("items: %+v", items)
	}
	if got := toPreflightItems(nil, func(s string) string { return s }); got == nil {
		t.Error("lege lijst moet [] zijn")
	}
}

func TestPreflightIsRegisteredWithMessages(t *testing.T) {
	for _, lang := range []string{"nl", "en"} {
		msg := translations(lang)
		if msg["command.preflight"] == "" || msg["usage.preflight"] == "" {
			t.Errorf("%s: teksten ontbreken", lang)
		}
		if !strings.Contains(helpText(commands(), msg), "preflight") {
			t.Errorf("%s: preflight staat niet in help", lang)
		}
	}
}
