package adapters

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestParseAdapterKind(t *testing.T) {
	cases := []struct {
		in   string
		want string
		bad  bool
	}{
		{"", AdapterReal, false},
		{"fake", AdapterFake, false},
		{" FAKE ", AdapterFake, false},
		{"real", AdapterReal, false},
		{"onzin", "", true},
	}
	for _, c := range cases {
		got, err := ParseAdapterKind(c.in)
		if c.bad {
			if !errors.Is(err, ErrUnknownAdapter) || !strings.Contains(err.Error(), "onzin") {
				t.Errorf("%q: fout %v", c.in, err)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Errorf("%q: kreeg %q, %v", c.in, got, err)
		}
	}
}

func TestParseScenario(t *testing.T) {
	sc, err := ParseScenario([]byte(`{"name":"x","version":"6.4-1","privileges":["Sys.Audit"],"fail":{"storage":"stuk"}}`))
	if err != nil || sc.Version != "6.4-1" || sc.Fail[StepStorage] != "stuk" || len(sc.Privileges) != 1 {
		t.Fatalf("kreeg %+v, %v", sc, err)
	}
	if _, err := ParseScenario([]byte(`{}`)); err != nil {
		t.Errorf("leeg object moet geldig zijn: %v", err)
	}
	for _, bad := range []string{`{"fail":{"onbekend":"x"}}`, `{"foo":1}`, `niet json`} {
		if _, err := ParseScenario([]byte(bad)); !errors.Is(err, ErrScenarioInvalid) {
			t.Errorf("%s: fout %v", bad, err)
		}
	}
}

func TestFailureFor(t *testing.T) {
	sc := Scenario{Fail: map[string]string{StepVersion: "boem"}}
	err := sc.FailureFor(StepVersion)
	if !errors.Is(err, ErrStepFailed) || !strings.Contains(err.Error(), "boem") || !strings.Contains(err.Error(), StepVersion) {
		t.Errorf("fout %v", err)
	}
	if sc.FailureFor(StepStorage) != nil {
		t.Error("andere stap hoort geen fout te geven")
	}
	if (Scenario{}).FailureFor(StepVersion) != nil {
		t.Error("leeg scenario hoort geen fout te geven")
	}
}

func TestParseVersion(t *testing.T) {
	cases := []struct {
		in       string
		maj, min int
		bad      bool
	}{
		{"8.2.4", 8, 2, false},
		{"7.4-1", 7, 4, false},
		{"pve-manager/8.1.3/abc", 8, 1, false},
		{"8", 8, 0, false},
		{"abc", 0, 0, true},
		{"", 0, 0, true},
	}
	for _, c := range cases {
		maj, min, err := ParseVersion(c.in)
		if c.bad != (err != nil) || (!c.bad && (maj != c.maj || min != c.min)) {
			t.Errorf("%q: %d.%d %v", c.in, maj, min, err)
		}
	}
}

func TestCheckVersion(t *testing.T) {
	for _, ok := range []string{"8.0", "8.2.4", "9.1"} {
		if err := CheckVersion(ok); err != nil {
			t.Errorf("%s: %v", ok, err)
		}
	}
	for _, old := range []string{"7.4-1", "6.4-1"} {
		if err := CheckVersion(old); !errors.Is(err, ErrVersionTooOld) || !strings.Contains(err.Error(), old) {
			t.Errorf("%s: %v", old, err)
		}
	}
	if err := CheckVersion("x"); err == nil || errors.Is(err, ErrVersionTooOld) {
		t.Errorf("onleesbaar: %v", err)
	}
}

func TestMissingPrivileges(t *testing.T) {
	if got := MissingPrivileges(RequiredPrivileges); got == nil || len(got) != 0 {
		t.Errorf("alles aanwezig: %v", got)
	}
	if got := MissingPrivileges(nil); !reflect.DeepEqual(got, RequiredPrivileges) {
		t.Errorf("niets aanwezig: %v", got)
	}
	got := MissingPrivileges([]string{"Sys.Audit"})
	if len(got) != len(RequiredPrivileges)-1 || got[0] != "VM.Allocate" {
		t.Errorf("deels: %v", got)
	}
}

var goodStorage = []Storage{{Name: "local-lvm", Type: "lvmthin", Content: []string{"rootdir"}, FreeBytes: 10 << 30, Active: true}}
var goodBridge = []Bridge{{Name: "vmbr0", Address: "10.0.0.1/24"}}

func TestBuildHostCheck(t *testing.T) {
	hc := BuildHostCheck("h", "fake", "8.2.4", RequiredPrivileges, goodStorage, goodBridge)
	if !hc.OK || !hc.VersionOK || hc.Problems == nil || len(hc.Problems) != 0 || hc.MissingPrivileges == nil {
		t.Errorf("goed rapport: %+v", hc)
	}
	hc = BuildHostCheck("h", "fake", "6.4-1", []string{"Sys.Audit"},
		[]Storage{{Name: "x", Content: []string{"iso"}, Active: true}}, nil)
	if hc.OK || hc.VersionOK || len(hc.Problems) != 4 {
		t.Fatalf("slecht rapport: %+v", hc)
	}
	for i, want := range []string{"te oud", "Ontbrekende rechten: VM.Allocate", "rootdir", "bridge"} {
		if !strings.Contains(hc.Problems[i], want) {
			t.Errorf("probleem %d = %q, wil %q", i, hc.Problems[i], want)
		}
	}
	inactive := []Storage{{Name: "x", Content: []string{"rootdir"}, Active: false}}
	hc = BuildHostCheck("h", "fake", "8.2.4", RequiredPrivileges, inactive, goodBridge)
	if hc.OK || len(hc.Problems) != 1 {
		t.Errorf("inactieve opslag: %+v", hc)
	}
}

func TestFormatHostCheck(t *testing.T) {
	hc := BuildHostCheck("demo", "fake", "8.2.4", RequiredPrivileges, goodStorage, goodBridge)
	out := FormatHostCheck(hc)
	for _, want := range []string{"demo", "fake", "8.2.4 (ok)", "local-lvm", "vmbr0", "Uitkomst: gereed"} {
		if !strings.Contains(out, want) {
			t.Errorf("mist %q in:\n%s", want, out)
		}
	}
	if !strings.HasSuffix(out, "\n") || strings.Contains(out, "Problemen") {
		t.Errorf("opmaak:\n%s", out)
	}
	bad := FormatHostCheck(BuildHostCheck("demo", "fake", "6.4-1", nil, nil, nil))
	for _, want := range []string{"6.4-1 (te oud)", "ontbreekt: VM.Allocate", "Problemen", "- ", "Uitkomst: niet gereed"} {
		if !strings.Contains(bad, want) {
			t.Errorf("mist %q in:\n%s", want, bad)
		}
	}
}

func TestFriendlyError(t *testing.T) {
	_, unknown := ParseAdapterKind("onzin")
	cases := []struct {
		err  error
		want []string
	}{
		{unknown, []string{"onzin", "fake, real"}},
		{CheckVersion("6.4-1"), []string{"te oud", "6.4-1", "minimaal Proxmox VE 8.0", "Werk Proxmox bij"}},
		{ErrHostNotReady, []string{"niet gereed", "opnieuw"}},
		{Scenario{Fail: map[string]string{StepVersion: "boem"}}.FailureFor(StepVersion), []string{"boem", "Controleer adres"}},
		{ErrScenarioInvalid, []string{"versie-te-oud"}},
		{ErrUsage, []string{"app help"}},
		{errors.New("kapot"), []string{"Er ging iets mis", "kapot"}},
	}
	for _, c := range cases {
		got := FriendlyError(c.err)
		for _, w := range c.want {
			if !strings.Contains(got, w) {
				t.Errorf("%v: mist %q in %q", c.err, w, got)
			}
		}
	}
	if FriendlyError(nil) != "" {
		t.Error("nil geeft lege tekst")
	}
}

func TestExitCode(t *testing.T) {
	_, unknown := ParseAdapterKind("x")
	cases := []struct {
		err  error
		want int
	}{
		{nil, 0}, {unknown, 2}, {ErrScenarioInvalid, 2}, {ErrUsage, 2},
		{ErrVersionTooOld, 1}, {ErrHostNotReady, 1}, {ErrStepFailed, 1}, {errors.New("x"), 1},
	}
	for _, c := range cases {
		if got := ExitCode(c.err); got != c.want {
			t.Errorf("%v: %d, wil %d", c.err, got, c.want)
		}
	}
}

func TestSplitGlobalArgs(t *testing.T) {
	opts, rest, err := SplitGlobalArgs([]string{"--adapter", "fake", "host", "--json", "check", "--scenario=versie-te-oud", "demo"})
	if err != nil || opts.Adapter != "fake" || !opts.JSON || opts.Scenario != "versie-te-oud" ||
		!reflect.DeepEqual(rest, []string{"host", "check", "demo"}) {
		t.Errorf("kreeg %+v %v %v", opts, rest, err)
	}
	_, rest, err = SplitGlobalArgs([]string{"--adapter=real", "status", "--help"})
	if err != nil || !reflect.DeepEqual(rest, []string{"status", "--help"}) {
		t.Errorf("overige vlaggen: %v %v", rest, err)
	}
	for _, bad := range [][]string{{"--adapter"}, {"status", "--scenario"}} {
		if _, _, err := SplitGlobalArgs(bad); !errors.Is(err, ErrUsage) {
			t.Errorf("%v: fout %v", bad, err)
		}
	}
}

func TestAuthHeader(t *testing.T) {
	if got := AuthHeader("root@pam!fosyx", "abc"); got != "PVEAPIToken=root@pam!fosyx=abc" {
		t.Errorf("kreeg %q", got)
	}
}
