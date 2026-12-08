package hosts

import (
	"context"
	"errors"
	"strings"
	"testing"

	"fosyxinstaller/features/adapters"
)

func runPreflight(mod func(*adapters.SystemInfo)) []PreflightCheck {
	info := adapters.DefaultFakeSystemInfo()
	if mod != nil {
		mod(&info)
	}
	pm := adapters.NewFakeProxmox(adapters.Scenario{})
	pm.SetSystemInfo(info)
	return Preflight(context.Background(), pm)
}

func pf(t *testing.T, cs []PreflightCheck, name string) PreflightCheck {
	t.Helper()
	for _, c := range cs {
		if c.Name == name {
			return c
		}
	}
	t.Fatalf("controle %q ontbreekt", name)
	return PreflightCheck{}
}

func TestPreflightGoodHostHasSevenOKChecks(t *testing.T) {
	cs := runPreflight(nil)
	want := []string{"cpu", "geheugen", "schijf", "netwerk", "klok", "dns", "internet"}
	if len(cs) != 7 {
		t.Fatalf("aantal = %d", len(cs))
	}
	for i, c := range cs {
		if c.Name != want[i] || c.Outcome != PreflightOK {
			t.Errorf("%d: %+v", i, c)
		}
	}
	if HasError(cs) {
		t.Error("HasError moet false zijn")
	}
}

func TestPreflightLowResourcesAreErrorsWithNeededAndPresent(t *testing.T) {
	cases := []struct {
		name, name2 string
		mod         func(*adapters.SystemInfo)
		need, have  string
	}{
		{"geheugen", "mem", func(i *adapters.SystemInfo) { i.MemoryMB = 2048 }, "nodig: 4096 MB", "aanwezig: 2048 MB"},
		{"cpu", "cpu", func(i *adapters.SystemInfo) { i.CPUCores = 1 }, "nodig: 2", "aanwezig: 1"},
		{"schijf", "disk", func(i *adapters.SystemInfo) { i.DiskFreeGB = 10 }, "nodig: 20", "aanwezig: 10"},
	}
	for _, c := range cases {
		cs := runPreflight(c.mod)
		got := pf(t, cs, c.name)
		if got.Outcome != PreflightError || !strings.Contains(got.Message, c.need) || !strings.Contains(got.Message, c.have) {
			t.Errorf("%s: %+v", c.name, got)
		}
		if !HasError(cs) {
			t.Errorf("%s: HasError false", c.name)
		}
	}
}

func TestPreflightClockSkewIsWarningWithAdvice(t *testing.T) {
	cs := runPreflight(func(i *adapters.SystemInfo) { i.ClockSkewSeconds = 30 })
	c := pf(t, cs, "klok")
	if c.Outcome != PreflightWarn || !strings.Contains(c.Message, "NTP") {
		t.Errorf("%+v", c)
	}
	if HasError(cs) {
		t.Error("waarschuwing is geen fout")
	}
	if got := pf(t, runPreflight(func(i *adapters.SystemInfo) { i.ClockSkewSeconds = -5 }), "klok"); got.Outcome != PreflightOK {
		t.Errorf("5 s is nog ok: %+v", got)
	}
	if got := pf(t, runPreflight(func(i *adapters.SystemInfo) { i.ClockSkewSeconds = -6 }), "klok"); got.Outcome != PreflightWarn {
		t.Errorf("-6 s: %+v", got)
	}
}

func TestPreflightMeasurementErrorShowsCause(t *testing.T) {
	cs := runPreflight(func(i *adapters.SystemInfo) { i.DNSOK = false; i.DNSErr = errors.New("time-out bij resolver") })
	c := pf(t, cs, "dns")
	if c.Outcome != PreflightError || !strings.Contains(c.Message, "time-out bij resolver") {
		t.Errorf("%+v", c)
	}
	if !HasError(cs) || pf(t, cs, "internet").Outcome != PreflightOK {
		t.Error("alleen dns hoort te falen")
	}
}

func TestPreflightUnreachableIsError(t *testing.T) {
	for _, n := range []string{"netwerk", "internet", "dns"} {
		cs := runPreflight(func(i *adapters.SystemInfo) {
			i.NetworkOK = n != "netwerk"
			i.InternetOK = n != "internet"
			i.DNSOK = n != "dns"
		})
		if pf(t, cs, n).Outcome != PreflightError {
			t.Errorf("%s: %+v", n, pf(t, cs, n))
		}
	}
}

func TestPreflightSystemInfoFailureGivesSevenErrors(t *testing.T) {
	cs := Preflight(context.Background(), adapters.NewRealProxmox("https://x", "n", "t", "s", "", nil))
	if len(cs) != 7 || !HasError(cs) {
		t.Fatalf("%+v", cs)
	}
	for _, c := range cs {
		if c.Outcome != PreflightError || c.Message == "" {
			t.Errorf("%+v", c)
		}
	}
}

func TestHasError(t *testing.T) {
	if HasError(nil) || HasError([]PreflightCheck{{Outcome: PreflightOK}, {Outcome: PreflightWarn}}) {
		t.Error("geen fout verwacht")
	}
	if !HasError([]PreflightCheck{{Outcome: PreflightOK}, {Outcome: PreflightError}}) {
		t.Error("fout verwacht")
	}
}
