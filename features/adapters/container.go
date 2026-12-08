package adapters

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

// ErrContainerNotFound: een container met deze naam bestaat niet (bij StartContainer).
var ErrContainerNotFound = errors.New("container not found")

// Statussen van een container.
const (
	ContainerRunning = "running"
	ContainerStopped = "stopped"
)

// ContainerSpec beschrijft een aan te maken container op naam. Met DHCP true
// zijn IP en Gateway leeg; anders zijn beide gevuld. Template is een
// Debian-LXC-sjabloon, bv. "local:vztmpl/debian-12-standard_12.7-1_amd64.tar.zst".
type ContainerSpec struct {
	Name     string `json:"name"`
	Storage  string `json:"storage"`
	Bridge   string `json:"bridge"`
	DHCP     bool   `json:"dhcp"`
	IP       string `json:"ip,omitempty"`      // CIDR, bv. 192.168.1.50/24
	Gateway  string `json:"gateway,omitempty"` // bv. 192.168.1.1
	MemoryMB int    `json:"memory_mb"`
	Cores    int    `json:"cores"`
	DiskGB   int    `json:"disk_gb"`
	Template string `json:"template"`
}

// ContainerInfo is een bestaande container: de instellingen plus de status.
type ContainerInfo struct {
	Spec   ContainerSpec `json:"spec"`
	Status string        `json:"status"` // ContainerRunning of ContainerStopped
}

// InsufficientStorageScenario is het nepscenario waarin CreateContainer (en
// CreateLXC) faalt met de leesbare oorzaak 'onvoldoende opslagruimte'.
func InsufficientStorageScenario() Scenario {
	return Scenario{Name: "opslag-vol", Fail: map[string]string{StepCreate: "onvoldoende opslagruimte"}}
}

// fakeContainerStore houdt de containers per nephost in het geheugen bij.
type fakeContainerStore struct {
	mu    sync.Mutex
	items map[string]ContainerInfo
}

var fakeContainers sync.Map // *FakeProxmox -> *fakeContainerStore

func (f *FakeProxmox) containerStore() *fakeContainerStore {
	v, _ := fakeContainers.LoadOrStore(f, &fakeContainerStore{items: map[string]ContainerInfo{}})
	return v.(*fakeContainerStore)
}

// recordName schrijft een aanroep op naam naar Calls, bv. "create-container core".
func (f *FakeProxmox) recordName(op, name string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, op+" "+name)
}

// anyContainerRunning meldt of een container op naam draait.
func (f *FakeProxmox) anyContainerRunning() bool {
	s := f.containerStore()
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, info := range s.items {
		if info.Status == ContainerRunning {
			return true
		}
	}
	return false
}

// GetContainer geeft de container met zijn instellingen en status; een
// onbekende naam geeft (leeg, false, nil): geen fout.
func (f *FakeProxmox) GetContainer(ctx context.Context, name string) (ContainerInfo, bool, error) {
	s := f.containerStore()
	s.mu.Lock()
	defer s.mu.Unlock()
	info, ok := s.items[name]
	return info, ok, nil
}

// CreateContainer maakt een gestopte container; het sjabloon wordt niet echt
// gedownload. Het scenario-falen van StepCreate geeft een leesbare fout.
// De aanroep komt altijd in Calls, ook als hij mislukt.
func (f *FakeProxmox) CreateContainer(ctx context.Context, spec ContainerSpec) error {
	f.recordName("create-container", spec.Name)
	if err := f.sc.FailureFor(StepCreate); err != nil {
		return err
	}
	s := f.containerStore()
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[spec.Name]; ok {
		return fmt.Errorf("container %q bestaat al", spec.Name)
	}
	s.items[spec.Name] = ContainerInfo{Spec: spec, Status: ContainerStopped}
	return nil
}

// StartContainer zet de container op 'running'; onbekend geeft ErrContainerNotFound.
func (f *FakeProxmox) StartContainer(ctx context.Context, name string) error {
	f.recordName("start-container", name)
	if err := f.sc.FailureFor(StepStart); err != nil {
		return err
	}
	s := f.containerStore()
	s.mu.Lock()
	defer s.mu.Unlock()
	info, ok := s.items[name]
	if !ok {
		return fmt.Errorf("%w: %s", ErrContainerNotFound, name)
	}
	info.Status = ContainerRunning
	s.items[name] = info
	return nil
}

// De echte adapter ondersteunt de naam-gebaseerde functies nog niet.
var errRealContainerTODO = fmt.Errorf("%w: containers op naam worden nog niet ondersteund door de echte adapter", ErrStepFailed)

func (p *RealProxmox) GetContainer(ctx context.Context, name string) (ContainerInfo, bool, error) {
	return ContainerInfo{}, false, errRealContainerTODO
}

func (p *RealProxmox) CreateContainer(ctx context.Context, spec ContainerSpec) error {
	return errRealContainerTODO
}

func (p *RealProxmox) StartContainer(ctx context.Context, name string) error {
	return errRealContainerTODO
}
