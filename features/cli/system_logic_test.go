package cli

import (
	"errors"
	"strings"
	"testing"

	"fosyxinstaller/features/adapters"
)

func TestParseSystemArgs(t *testing.T) {
	ok := []struct {
		args []string
		want systemArgs
	}{
		{[]string{"pve1"}, systemArgs{Host: "pve1"}},
		{[]string{"pve1", "--json"}, systemArgs{Host: "pve1", JSON: true}},
		{[]string{"--json", "pve1"}, systemArgs{Host: "pve1", JSON: true}},
	}
	for _, tc := range ok {
		got, err := parseSystemArgs(tc.args)
		if err != nil || got != tc.want {
			t.Errorf("%v: %+v %v", tc.args, got, err)
		}
	}
	for _, args := range [][]string{nil, {"--json"}, {""}, {"--bogus", "pve1"}, {"pve1", "--x"}, {"a", "b"}} {
		if _, err := parseSystemArgs(args); err == nil {
			t.Errorf("%v: fout verwacht", args)
		}
	}
}

func TestApplyFakeDNSFail(t *testing.T) {
	env := func(v string) func(string) string { return func(string) string { return v } }
	sc := applyFakeDNSFail(adapters.Scenario{}, env("1"))
	if sc.System == nil || sc.System.DNSOK || sc.System.DNSErr == nil || sc.System.MemoryMB != 8192 || sc.System.CPUErr != nil {
		t.Fatalf("dns-fout: %+v", sc.System)
	}
	if got := applyFakeDNSFail(adapters.Scenario{}, env("")); got.System != nil {
		t.Errorf("leeg moet ongewijzigd zijn: %+v", got.System)
	}
	in := adapters.DefaultFakeSystemInfo()
	in.MemoryMB = 2048
	base := adapters.Scenario{System: &in}
	got := applyFakeDNSFail(base, env("1"))
	if got.System.MemoryMB != 2048 || got.System.DNSOK || !in.DNSOK {
		t.Errorf("kopie verwacht, invoer ongemoeid: %+v %+v", got.System, in)
	}
}

func TestSystemReportFor(t *testing.T) {
	in := adapters.DefaultFakeSystemInfo()
	in.DNSOK = false
	in.DNSErr = errors.New("geheim123 lookup")
	rep := systemReportFor(in, func(s string) string { return strings.ReplaceAll(s, "geheim123", "***") })
	if rep.CPUCores != 4 || rep.MemoryMB != 8192 || rep.DiskFreeGB != 100 || !rep.NetworkOK || !rep.InternetOK ||
		rep.DNSName != "install.fosyx.com" || rep.DNSOK {
		t.Errorf("waarden: %+v", rep)
	}
	if rep.DNSError != "*** lookup" || rep.CPUError != "" || rep.MemoryError != "" || rep.InternetError != "" {
		t.Errorf("fouten: %+v", rep)
	}
}

func TestFormatSystemReport(t *testing.T) {
	msg := translations("nl")
	in := adapters.DefaultFakeSystemInfo()
	out := formatSystemReport(systemReportFor(in, func(s string) string { return s }), msg)
	for _, want := range []string{"METING", "WAARDE", "4 kernen", "8192 MB", "100 GB", "0 seconden", "ok (install.fosyx.com)"} {
		if !strings.Contains(out, want) {
			t.Errorf("mist %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "fout") || strings.Count(out, "\n") != 8 {
		t.Errorf("onverwacht:\n%s", out)
	}
	in.DNSOK = false
	in.DNSErr = errors.New("lookup mislukt")
	out = formatSystemReport(systemReportFor(in, func(s string) string { return s }), msg)
	if strings.Count(out, "fout:") != 1 || !strings.Contains(out, "fout: lookup mislukt") {
		t.Errorf("dns-fout:\n%s", out)
	}
}

func TestSystemIsRegisteredWithMessages(t *testing.T) {
	cmd, _, found := findCommand(commands(), []string{"system"})
	if !found || cmd.name != "system" {
		t.Fatal("system ontbreekt")
	}
	for _, lang := range []string{"nl", "en"} {
		msg := translations(lang)
		if msg["command.system"] == "" || msg["usage.system"] == "" || !strings.Contains(helpText(commands(), msg), "system") {
			t.Errorf("%s: teksten ontbreken", lang)
		}
	}
}
