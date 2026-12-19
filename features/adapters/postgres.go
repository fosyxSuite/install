package adapters

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// CoreDBTemplate is het Debian 13-sjabloon voor de core-db-container.
const CoreDBTemplate = "local:vztmpl/debian-13-standard_13.0-1_amd64.tar.zst"

// PostgresSpec beschrijft de core-db-container.
type PostgresSpec struct {
	Name     string // standaard "core-db"
	VMID     int
	Template string
	Storage  string
	Bridge   string
}

// PostgresHost beheert de PostgreSQL-container van Core.
type PostgresHost interface {
	Exists(ctx context.Context, name string) (bool, int, error)
	Create(ctx context.Context, spec PostgresSpec) error
	Install(ctx context.Context, vmid int, password, coreNetwork string) error
	WaitReady(ctx context.Context, vmid int, timeout time.Duration) error
	Address(ctx context.Context, vmid int) (string, error)
	Delete(ctx context.Context, vmid int) error
}

var _ PostgresHost = (*FakePostgres)(nil)

// FakePostgres is een geheugen-nephost op naam.
type FakePostgres struct {
	mu         sync.Mutex
	Containers map[string]PostgresSpec
	Commands   []string
	Deleted    []int
	// Scenario-velden: een niet-nil waarde laat de stap falen.
	CreateErr  error
	InstallErr error
	WaitErr    error
}

// NewFakePostgres geeft een lege nephost.
func NewFakePostgres() *FakePostgres {
	return &FakePostgres{Containers: map[string]PostgresSpec{}}
}

func (f *FakePostgres) byVMID(vmid int) (string, bool) {
	for n, s := range f.Containers {
		if s.VMID == vmid {
			return n, true
		}
	}
	return "", false
}

// Exists meldt of een container met deze naam bestaat en welke VMID.
func (f *FakePostgres) Exists(ctx context.Context, name string) (bool, int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	s, ok := f.Containers[name]
	return ok, s.VMID, nil
}

// Create legt de container vast (naam standaard core-db).
func (f *FakePostgres) Create(ctx context.Context, spec PostgresSpec) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.CreateErr != nil {
		return f.CreateErr
	}
	if spec.Name == "" {
		spec.Name = "core-db"
	}
	if spec.Template == "" {
		spec.Template = CoreDBTemplate
	}
	if f.Containers == nil {
		f.Containers = map[string]PostgresSpec{}
	}
	if _, ok := f.Containers[spec.Name]; ok {
		return fmt.Errorf("container %s bestaat al", spec.Name)
	}
	f.Containers[spec.Name] = spec
	return nil
}

// Install legt de commando's uit PostgresCommands vast.
func (f *FakePostgres) Install(ctx context.Context, vmid int, password, coreNetwork string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.InstallErr != nil {
		return fmt.Errorf("%s", maskSecrets(f.InstallErr.Error(), []string{password}))
	}
	if _, ok := f.byVMID(vmid); !ok {
		return fmt.Errorf("container %d niet gevonden", vmid)
	}
	f.Commands = append(f.Commands, PostgresCommands(password, coreNetwork)...)
	return nil
}

// WaitReady slaagt meteen, tenzij WaitErr gezet is.
func (f *FakePostgres) WaitReady(ctx context.Context, vmid int, timeout time.Duration) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.WaitErr
}

// Address geeft een vast IPv4-adres per container (10.0.0.<vmid%100+2>).
func (f *FakePostgres) Address(ctx context.Context, vmid int) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.byVMID(vmid); !ok {
		return "", fmt.Errorf("container %d niet gevonden", vmid)
	}
	return fmt.Sprintf("10.0.0.%d", vmid%100+2), nil
}

// Delete verwijdert de container.
func (f *FakePostgres) Delete(ctx context.Context, vmid int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	n, ok := f.byVMID(vmid)
	if !ok {
		return fmt.Errorf("container %d niet gevonden", vmid)
	}
	delete(f.Containers, n)
	f.Deleted = append(f.Deleted, vmid)
	return nil
}

// Executed geeft een kopie van de vastgelegde commando's.
func (f *FakePostgres) Executed() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.Commands...)
}
