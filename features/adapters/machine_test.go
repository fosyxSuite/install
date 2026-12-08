package adapters

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestCheckMachineSupported(t *testing.T) {
	good := MachineInfo{OS: "debian", Version: "12", Arch: "amd64", Root: true}
	tests := []struct {
		name   string
		mod    func(m *MachineInfo)
		reason string // leeg = ondersteund
	}{
		{"debian 12", func(m *MachineInfo) {}, ""},
		{"debian 13", func(m *MachineInfo) { m.Version = "13" }, ""},
		{"hoofdletters", func(m *MachineInfo) { m.OS = "Debian" }, ""},
		{"ubuntu", func(m *MachineInfo) { m.OS = "ubuntu"; m.Version = "22.04" }, "ubuntu"},
		{"debian 11", func(m *MachineInfo) { m.Version = "11" }, "11"},
		{"arm", func(m *MachineInfo) { m.Arch = "arm64" }, "arm64"},
		{"geen root", func(m *MachineInfo) { m.Root = false }, "root"},
		{"al Proxmox", func(m *MachineInfo) { m.ProxmoxInstalled = true }, "host add"},
	}
	for _, tt := range tests {
		m := good
		tt.mod(&m)
		err := CheckMachineSupported(m)
		if tt.reason == "" {
			if err != nil {
				t.Errorf("%s: onverwachte fout %v", tt.name, err)
			}
			continue
		}
		if !errors.Is(err, ErrUnsupportedMachine) || !strings.Contains(err.Error(), tt.reason) {
			t.Errorf("%s: fout %v moet %q noemen", tt.name, err, tt.reason)
		}
	}
}

func TestFakeMachineDefaultsAndUnsupportedScenario(t *testing.T) {
	ctx := context.Background()
	info, err := NewFakeMachine(Scenario{}).Detect(ctx)
	if err != nil || CheckMachineSupported(info) != nil {
		t.Fatalf("standaard moet ondersteund zijn: %+v %v", info, err)
	}
	info, _ = NewFakeMachine(Scenario{Name: ScenarioUnsupportedMachine}).Detect(ctx)
	if CheckMachineSupported(info) == nil {
		t.Errorf("scenario niet-ondersteund moet afgekeurd worden: %+v", info)
	}
	if _, ok := BuiltinScenarios()[ScenarioUnsupportedMachine]; !ok {
		t.Error("scenario niet-ondersteund moet ingebouwd zijn")
	}
}

func TestFakeMachineRecordsStepsFailureAndToken(t *testing.T) {
	ctx := context.Background()
	m := NewFakeMachine(Scenario{Fail: map[string]string{StepProxmoxPackages: "apt faalde"}})
	if err := m.Apply(ctx, StepProxmoxRepository); err != nil {
		t.Fatal(err)
	}
	err := m.Apply(ctx, StepProxmoxPackages)
	if err == nil || !strings.Contains(err.Error(), "apt faalde") {
		t.Fatalf("stap moest falen met oorzaak: %v", err)
	}
	if err := m.Undo(ctx, StepProxmoxRepository); err != nil {
		t.Fatal(err)
	}
	id, secret, err := m.CreateToken(ctx)
	if err != nil || id == "" || secret == "" {
		t.Fatalf("token: %q %q %v", id, secret, err)
	}
	want := "apply proxmox-repository,apply proxmox-packages,undo proxmox-repository,token"
	if got := strings.Join(m.Calls(), ","); got != want {
		t.Errorf("calls %q, wil %q", got, want)
	}
}

func TestProxmoxInstallStepsOrderAndNewMachine(t *testing.T) {
	got := strings.Join(ProxmoxInstallSteps(), ",")
	if got != "proxmox-repository,proxmox-packages,proxmox-storage,proxmox-network" {
		t.Errorf("volgorde %q", got)
	}
	if _, ok := NewMachine(AdapterFake, Scenario{}).(*FakeMachine); !ok {
		t.Error("fake moet FakeMachine geven")
	}
	if _, ok := NewMachine(AdapterReal, Scenario{}).(*RealMachine); !ok {
		t.Error("real moet RealMachine geven")
	}
}
