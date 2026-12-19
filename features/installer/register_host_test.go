package installer

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"fosyxinstaller/features/adapters"
)

var regSpec = RegisterSpec{Name: "pve1", Address: "192.168.1.10", Port: 8006}

func regHost(addr, status string) adapters.CoreHost {
	return adapters.CoreHost{ID: 1, Name: "x", Address: addr, Port: 8006, Status: status}
}

func TestDecideRegistration(t *testing.T) {
	same := []adapters.CoreHost{regHost("192.168.1.10", "verbonden")}
	other := []adapters.CoreHost{regHost("10.0.0.5", "verbonden")}
	tests := []struct {
		name  string
		hosts []adapters.CoreHost
		token bool
		want  RegisterDecision
		err   error
	}{
		{"leeg zonder token", nil, false, RegisterNew, nil},
		{"leeg met token vervangt", nil, true, RegisterReplaceToken, nil},
		{"zelfde adres slaat over", same, true, RegisterSkip, nil},
		{"zelfde adres zonder token slaat ook over", same, false, RegisterSkip, nil},
		{"ander adres is CE-limiet", other, false, "", ErrCELimit},
		{"ander adres met token is CE-limiet", other, true, "", ErrCELimit},
	}
	for _, tc := range tests {
		got, err := DecideRegistration(tc.hosts, "192.168.1.10", tc.token)
		if got != tc.want || !errors.Is(err, tc.err) {
			t.Errorf("%s: got %q, %v", tc.name, got, err)
		}
	}
}

func runReg(t *testing.T, scenario string) (*adapters.FakeRegistry, Created, error, int) {
	t.Helper()
	reg, err := adapters.NewFakeRegistry(scenario, "")
	if err != nil {
		t.Fatal(err)
	}
	sleeps := 0
	c, err := runRegisterHost(context.Background(), reg, reg, regSpec, func(time.Duration) { sleeps++ }, nil)
	return reg, c, err, sleeps
}

func count(calls []string, name string) int {
	n := 0
	for _, c := range calls {
		if c == name {
			n++
		}
	}
	return n
}

func TestRunRegisterHostCreatesTokenAndConnectedHost(t *testing.T) {
	reg, c, err, _ := runReg(t, "")
	if err != nil || c.Made {
		t.Fatalf("err %v, created %+v", err, c)
	}
	calls := reg.Calls()
	if count(calls, "create-token") != 1 || count(calls, "add-host") != 1 || count(calls, "delete-token") != 0 {
		t.Errorf("aanroepen: %v", calls)
	}
	hosts, _ := reg.ListHosts(context.Background())
	if !HostConnected(hosts, regSpec.Address) || hosts[0].Port != 8006 || hosts[0].Name != "pve1" {
		t.Errorf("hosts: %+v", hosts)
	}
}

func TestRunRegisterHostSecondTimeSkipsAndCallsOnSkip(t *testing.T) {
	reg, _ := adapters.NewFakeRegistry("", "")
	noSleep := func(time.Duration) {}
	if _, err := runRegisterHost(context.Background(), reg, reg, regSpec, noSleep, nil); err != nil {
		t.Fatal(err)
	}
	skipped := false
	if _, err := runRegisterHost(context.Background(), reg, reg, regSpec, noSleep, func() { skipped = true }); err != nil {
		t.Fatal(err)
	}
	calls := reg.Calls()
	if !skipped || count(calls, "create-token") != 1 || count(calls, "add-host") != 1 {
		t.Errorf("skipped %v, aanroepen %v", skipped, calls)
	}
}

func TestRunRegisterHostReplacesExistingTokenWhenHostIsMissing(t *testing.T) {
	reg, _, err, _ := runReg(t, adapters.RegistryTokenExists)
	if err != nil {
		t.Fatal(err)
	}
	calls := reg.Calls()
	d, c := slices.Index(calls, "delete-token"), slices.Index(calls, "create-token")
	if d < 0 || c < d || count(calls, "create-token") != 1 || count(calls, "add-host") != 1 {
		t.Errorf("aanroepen: %v", calls)
	}
}

func TestRunRegisterHostCELimitCreatesNothing(t *testing.T) {
	reg, _, err, _ := runReg(t, adapters.RegistryCELimit)
	if !errors.Is(err, ErrCELimit) {
		t.Fatalf("err %v", err)
	}
	calls := reg.Calls()
	if count(calls, "create-token") != 0 || count(calls, "add-host") != 0 || count(calls, "delete-token") != 0 {
		t.Errorf("aanroepen: %v", calls)
	}
	if !strings.Contains(err.Error(), "één host") || strings.Contains(err.Error(), "Host toevoegen") {
		t.Errorf("tekst: %v", err)
	}
}

func TestRunRegisterHostFailuresExplainManualAddWithoutSecret(t *testing.T) {
	for _, sc := range []string{adapters.RegistryTokenFails, adapters.RegistryAddFails, adapters.RegistryDisconnected} {
		reg, _, err, sleeps := runReg(t, sc)
		if err == nil {
			t.Fatalf("%s: geen fout", sc)
		}
		msg := err.Error()
		for _, want := range []string{"Hosts → Host toevoegen", "192.168.1.10", "8006", "Core blijft draaien"} {
			if !strings.Contains(msg, want) {
				t.Errorf("%s: mist %q in %q", sc, want, msg)
			}
		}
		if strings.Contains(msg, "fake-token-secret") {
			t.Errorf("%s: geheim in melding", sc)
		}
		if sc == adapters.RegistryTokenFails && count(reg.Calls(), "add-host") != 0 {
			t.Errorf("host toegevoegd zonder token")
		}
		if sc == adapters.RegistryDisconnected && sleeps == 0 {
			t.Errorf("niet gewacht op verbinding")
		}
	}
}

func TestHostRegistered(t *testing.T) {
	mk := func(status string) RunResult {
		return RunResult{Steps: []StepResult{{Name: StepCore, Status: StatusDone}, {Name: StepRegisterHost, Status: status}}}
	}
	for status, want := range map[string]bool{StatusDone: true, StatusAlreadyDone: true, StatusFailed: false, StatusSkipped: false} {
		if got, present := HostRegistered(mk(status)); got != want || !present {
			t.Errorf("%s: %v %v", status, got, present)
		}
	}
	if got, present := HostRegistered(RunResult{Steps: []StepResult{{Name: StepCore, Status: StatusDone}}}); got || present {
		t.Errorf("zonder stap: %v %v", got, present)
	}
}

func TestRegisterFailureTextHasManualHintOnlyWithoutCELimit(t *testing.T) {
	got := RegisterFailureText(errors.New("pveum faalde"), regSpec)
	if !strings.HasPrefix(got, "host registreren mislukt: pveum faalde") || !strings.Contains(got, "Hosts → Host toevoegen") {
		t.Errorf("tekst: %q", got)
	}
	if ce := RegisterFailureText(ErrCELimit, regSpec); strings.Contains(ce, "Host toevoegen") || !strings.Contains(ce, "limiet van één host") {
		t.Errorf("CE-tekst: %q", ce)
	}
}
