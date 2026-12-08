package adapters

import (
	"context"
	"errors"
	"testing"
)

func TestRunHostCheck(t *testing.T) {
	cases := []struct {
		name    string
		sc      Scenario
		wantErr error
		wantOK  bool
	}{
		{"nephost in orde", Scenario{}, nil, true},
		{"versie te oud", BuiltinScenarios()["versie-te-oud"], ErrVersionTooOld, false},
		{"rechten ontbreken", BuiltinScenarios()["rechten-ontbreken"], ErrHostNotReady, false},
		{"verbinding mislukt", BuiltinScenarios()["verbinding-mislukt"], ErrStepFailed, false},
		{"opslagfout", Scenario{Fail: map[string]string{StepStorage: "stuk"}}, ErrStepFailed, false},
	}
	for _, c := range cases {
		hc, err := RunHostCheck(context.Background(), NewFakeProxmox(c.sc), "demo", AdapterFake)
		if c.wantErr == nil && err != nil || c.wantErr != nil && !errors.Is(err, c.wantErr) {
			t.Errorf("%s: fout %v", c.name, err)
		}
		if hc.OK != c.wantOK {
			t.Errorf("%s: OK=%v", c.name, hc.OK)
		}
	}
}

func TestRunHostCheckReportsDetails(t *testing.T) {
	hc, err := RunHostCheck(context.Background(), NewFakeProxmox(Scenario{Version: "6.4-1"}), "demo", AdapterFake)
	if !errors.Is(err, ErrVersionTooOld) || hc.Version != "6.4-1" || hc.VersionOK || hc.Host != "demo" || len(hc.Problems) == 0 {
		t.Errorf("rapport %+v, fout %v", hc, err)
	}
}
