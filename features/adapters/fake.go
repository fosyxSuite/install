package adapters

import (
	"context"
	"fmt"
	"sync"
)

// DefaultFakeVersion is de versie die de nephost meldt zonder scenario.
const DefaultFakeVersion = "8.2.4"

// FakeFingerprint is de vaste vingerafdruk van de nep-SSH-host.
const FakeFingerprint = "SHA256:FAKEFAKEFAKEFAKEFAKEFAKEFAKEFAKEFAKEFAKE000"

// FakeProxmox is een nephost zonder netwerkverkeer. Hij onthoudt de volgorde
// van de containeraanroepen (Calls), ook van mislukte aanroepen.
type FakeProxmox struct {
	sc    Scenario
	mu    sync.Mutex
	lxc   map[int]string // vmid -> "stopped" | "running"
	calls []string
}

// NewFakeProxmox maakt een nephost die het scenario volgt.
func NewFakeProxmox(sc Scenario) *FakeProxmox {
	return &FakeProxmox{sc: sc, lxc: map[int]string{}}
}

// AddExisting zet een container neer die de host al had (state "running" of
// "stopped"). Dit komt niet in Calls.
func (f *FakeProxmox) AddExisting(vmid int, state string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lxc[vmid] = state
}

// State geeft de toestand van een container en of hij bestaat.
func (f *FakeProxmox) State(vmid int) (string, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	st, ok := f.lxc[vmid]
	return st, ok
}

// Calls geeft een kopie van het aanroeplog, bv. "create 100", "start 100",
// "exec 100", "stop 100", "delete 100", "create-container core".
func (f *FakeProxmox) Calls() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string{}, f.calls...)
}

func (f *FakeProxmox) record(op string, vmid int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, fmt.Sprintf("%s %d", op, vmid))
}

func (f *FakeProxmox) Version(ctx context.Context) (string, error) {
	if err := f.sc.FailureFor(StepVersion); err != nil {
		return "", err
	}
	if f.sc.Version != "" {
		return f.sc.Version, nil
	}
	return DefaultFakeVersion, nil
}

func (f *FakeProxmox) Permissions(ctx context.Context) ([]string, error) {
	if err := f.sc.FailureFor(StepPermissions); err != nil {
		return nil, err
	}
	if f.sc.Privileges != nil {
		return append([]string{}, f.sc.Privileges...), nil
	}
	return append([]string{}, RequiredPrivileges...), nil
}

// Storages geeft de standaardopslag, of de lijst uit het scenario (ook leeg).
func (f *FakeProxmox) Storages(ctx context.Context) ([]Storage, error) {
	if err := f.sc.FailureFor(StepStorage); err != nil {
		return nil, err
	}
	if f.sc.Storages != nil {
		return append([]Storage{}, f.sc.Storages...), nil
	}
	return []Storage{
		{Name: "local-lvm", Type: "lvmthin", Content: []string{"rootdir", "images"}, FreeBytes: 100 << 30, Active: true},
		{Name: "local", Type: "dir", Content: []string{"vztmpl", "iso"}, FreeBytes: 40 << 30, Active: true},
	}, nil
}

// Bridges geeft vmbr0, of de lijst uit het scenario (ook leeg).
func (f *FakeProxmox) Bridges(ctx context.Context) ([]Bridge, error) {
	if err := f.sc.FailureFor(StepBridges); err != nil {
		return nil, err
	}
	if f.sc.Bridges != nil {
		return append([]Bridge{}, f.sc.Bridges...), nil
	}
	return []Bridge{{Name: "vmbr0", Address: "192.168.1.10/24"}}, nil
}

func (f *FakeProxmox) CreateLXC(ctx context.Context, spec LXCSpec) error {
	f.record("create", spec.VMID)
	if err := f.sc.FailureFor(StepCreate); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.lxc[spec.VMID]; ok {
		return fmt.Errorf("container %d bestaat al", spec.VMID)
	}
	f.lxc[spec.VMID] = "stopped"
	return nil
}

func (f *FakeProxmox) setState(step string, vmid int, state string) error {
	f.record(step, vmid)
	if err := f.sc.FailureFor(step); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.lxc[vmid]; !ok {
		return fmt.Errorf("container %d niet gevonden", vmid)
	}
	f.lxc[vmid] = state
	return nil
}

func (f *FakeProxmox) StartLXC(ctx context.Context, vmid int) error {
	return f.setState(StepStart, vmid, "running")
}

func (f *FakeProxmox) StopLXC(ctx context.Context, vmid int) error {
	return f.setState(StepStop, vmid, "stopped")
}

func (f *FakeProxmox) DeleteLXC(ctx context.Context, vmid int) error {
	f.record("delete", vmid)
	if err := f.sc.FailureFor(StepDelete); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.lxc[vmid]; !ok {
		return fmt.Errorf("container %d niet gevonden", vmid)
	}
	delete(f.lxc, vmid)
	return nil
}

// ExecInLXC voert een commando uit. De databasestap slaagt ook als een
// container op naam draait (zonder dat VMID bestaat).
func (f *FakeProxmox) ExecInLXC(ctx context.Context, vmid int, cmd []string) (ExecResult, error) {
	f.record("exec", vmid)
	if err := f.sc.FailureFor(StepExec); err != nil {
		return ExecResult{}, err
	}
	dbStep := len(cmd) > 0 && cmd[0] == DatabaseCmd
	if dbStep {
		if err := f.sc.FailureFor(StepDatabase); err != nil {
			return ExecResult{}, err
		}
		if f.anyContainerRunning() {
			return ExecResult{ExitCode: 0, Stdout: "ok\n"}, nil
		}
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.lxc[vmid] != "running" {
		return ExecResult{}, fmt.Errorf("container %d draait niet", vmid)
	}
	return ExecResult{ExitCode: 0, Stdout: "ok\n"}, nil
}

// FakeSSH is een nep-SSH-client zonder netwerkverkeer.
type FakeSSH struct {
	sc        Scenario
	connected bool
}

// NewFakeSSH maakt een nep-SSH die het scenario volgt.
func NewFakeSSH(sc Scenario) *FakeSSH { return &FakeSSH{sc: sc} }

func (s *FakeSSH) Connect(ctx context.Context, t SSHTarget) error {
	if err := s.sc.FailureFor(StepSSHConnect); err != nil {
		return err
	}
	if t.Fingerprint != FakeFingerprint {
		return fmt.Errorf("hostsleutel komt niet overeen met de bevestigde vingerafdruk")
	}
	s.connected = true
	return nil
}

func (s *FakeSSH) HostKeyFingerprint(ctx context.Context, addr string) (string, error) {
	if err := s.sc.FailureFor(StepSSHConnect); err != nil {
		return "", err
	}
	return FakeFingerprint, nil
}

func (s *FakeSSH) Run(ctx context.Context, cmd string) (ExecResult, error) {
	if err := s.sc.FailureFor(StepSSHRun); err != nil {
		return ExecResult{}, err
	}
	if !s.connected {
		return ExecResult{}, fmt.Errorf("niet verbonden")
	}
	return ExecResult{Stdout: "ok\n"}, nil
}

func (s *FakeSSH) Close() error {
	s.connected = false
	return nil
}
