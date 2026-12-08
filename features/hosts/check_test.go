package hosts

import (
	"context"
	"errors"
	"strings"
	"testing"

	"fosyxinstaller/features/adapters"
)

// noBridgeHost is een nephost zonder netwerkbridge.
type noBridgeHost struct{ *adapters.FakeProxmox }

func (noBridgeHost) Bridges(ctx context.Context) ([]adapters.Bridge, error) { return nil, nil }

func checkByName(t *testing.T, r HostReport, name string) Check {
	t.Helper()
	for _, c := range r.Checks {
		if c.Name == name {
			return c
		}
	}
	t.Fatalf("controle %q ontbreekt in %+v", name, r.Checks)
	return Check{}
}

func TestCheckHostGoodHostPassesEverything(t *testing.T) {
	r := CheckHost(context.Background(), adapters.NewFakeProxmox(adapters.Scenario{}))
	if len(r.Checks) != 4 {
		t.Fatalf("verwacht 4 controles, kreeg %d", len(r.Checks))
	}
	for _, c := range r.Checks {
		if c.Outcome != OutcomePass {
			t.Errorf("%s: %s (%s)", c.Name, c.Outcome, c.Message)
		}
	}
	if r.Outcome != OutcomePass {
		t.Errorf("samenvatting = %s", r.Outcome)
	}
}

func TestCheckHostMissingPrivilegesFailsWithAdvice(t *testing.T) {
	sc := adapters.Scenario{Privileges: []string{"Sys.Audit", "VM.Allocate"}}
	r := CheckHost(context.Background(), adapters.NewFakeProxmox(sc))
	c := checkByName(t, r, CheckPrivileges)
	if c.Outcome != OutcomeFail {
		t.Fatalf("uitkomst = %s", c.Outcome)
	}
	for _, p := range []string{"VM.PowerMgmt", "Datastore.AllocateSpace", "Datastore.Audit"} {
		if !strings.Contains(c.Advice, p) {
			t.Errorf("advies noemt %s niet: %s", p, c.Advice)
		}
	}
	if !strings.Contains(c.Advice, "Permission") {
		t.Errorf("advies zegt niet hoe toe te voegen: %s", c.Advice)
	}
	if r.Outcome != OutcomeFail {
		t.Errorf("samenvatting = %s", r.Outcome)
	}
}

func TestCheckHostOldVersionFails(t *testing.T) {
	r := CheckHost(context.Background(), adapters.NewFakeProxmox(adapters.Scenario{Version: "7.4"}))
	c := checkByName(t, r, CheckVersion)
	if c.Outcome != OutcomeFail || c.Advice == "" {
		t.Errorf("versiecontrole = %+v", c)
	}
	if r.Outcome != OutcomeFail {
		t.Errorf("samenvatting = %s", r.Outcome)
	}
}

func TestCheckHostWithoutBridgeFails(t *testing.T) {
	pm := noBridgeHost{adapters.NewFakeProxmox(adapters.Scenario{})}
	r := CheckHost(context.Background(), pm)
	if c := checkByName(t, r, CheckNetwork); c.Outcome != OutcomeFail || c.Advice == "" {
		t.Errorf("netwerkcontrole = %+v", c)
	}
	if r.Outcome != OutcomeFail {
		t.Errorf("samenvatting = %s", r.Outcome)
	}
}

func TestCheckHostAdapterErrorFailsOnlyThatCheck(t *testing.T) {
	sc := adapters.Scenario{Fail: map[string]string{adapters.StepStorage: "time-out"}}
	r := CheckHost(context.Background(), adapters.NewFakeProxmox(sc))
	c := checkByName(t, r, CheckStorage)
	if c.Outcome != OutcomeFail || !strings.Contains(c.Message, "time-out") {
		t.Errorf("opslagcontrole = %+v", c)
	}
	if checkByName(t, r, CheckVersion).Outcome != OutcomePass {
		t.Error("versiecontrole hoort te slagen")
	}
}

func TestJudgeStorage(t *testing.T) {
	st := func(free int64, active bool, content ...string) adapters.Storage {
		return adapters.Storage{Name: "s", Content: content, FreeBytes: free, Active: active}
	}
	tests := []struct {
		name string
		in   []adapters.Storage
		want string
	}{
		{"geen opslag", nil, OutcomeFail},
		{"geen rootdir", []adapters.Storage{st(100<<30, true, "iso")}, OutcomeFail},
		{"inactief", []adapters.Storage{st(100<<30, false, "rootdir")}, OutcomeFail},
		{"bijna vol", []adapters.Storage{st(1<<30, true, "rootdir")}, OutcomeFail},
		{"weinig ruimte", []adapters.Storage{st(10<<30, true, "rootdir")}, OutcomeWarn},
		{"genoeg", []adapters.Storage{st(50<<30, true, "rootdir")}, OutcomePass},
		{"grootste telt", []adapters.Storage{st(1<<30, true, "rootdir"), st(50<<30, true, "rootdir")}, OutcomePass},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := JudgeStorage(tc.in); got.Outcome != tc.want {
				t.Errorf("uitkomst = %s, wil %s (%s)", got.Outcome, tc.want, got.Message)
			}
		})
	}
}

func TestSummarize(t *testing.T) {
	p, w, f := Check{Outcome: OutcomePass}, Check{Outcome: OutcomeWarn}, Check{Outcome: OutcomeFail}
	tests := []struct {
		in   []Check
		want string
	}{
		{nil, OutcomePass},
		{[]Check{p, p}, OutcomePass},
		{[]Check{p, w}, OutcomeWarn},
		{[]Check{w, f, p}, OutcomeFail},
	}
	for _, tc := range tests {
		if got := Summarize(tc.in); got != tc.want {
			t.Errorf("Summarize(%v) = %s, wil %s", tc.in, got, tc.want)
		}
	}
}

func TestFailedCheck(t *testing.T) {
	c := FailedCheck(CheckVersion, errors.New("boem"))
	if c.Name != CheckVersion || c.Outcome != OutcomeFail || !strings.Contains(c.Message, "boem") || c.Advice == "" {
		t.Errorf("FailedCheck = %+v", c)
	}
}
