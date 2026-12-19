package adapters

import (
	"context"
	"fmt"
	"time"
)

// containerHost is wat HostPostgres van de nephost nodig heeft (PersistentFake voldoet).
type containerHost interface {
	GetContainer(ctx context.Context, name string) (ContainerInfo, bool, error)
	CreateContainer(ctx context.Context, spec ContainerSpec) error
	StartContainer(ctx context.Context, name string) error
	DeleteContainer(ctx context.Context, name string) error
}

// HostPostgres is de nep-PostgresHost op een (persistente) nephost: core-db is een
// container op naam, dus zichtbaar in fake-host.json. Scenario's:
//   - Fail voor StepDatabase laat Exists falen (vóór er iets is aangemaakt);
//   - dbm-installatie-mislukt laat Install falen (na het aanmaken);
//   - dbm-nooit-klaar laat WaitReady een time-out geven (na het aanmaken).
type HostPostgres struct {
	host containerHost
	vmid int
	sc   Scenario
}

var _ PostgresHost = (*HostPostgres)(nil)

// NewHostPostgres maakt de nep-PostgresHost; de container krijgt vmid coreVMID+1.
func NewHostPostgres(pm ProxmoxClient, coreVMID int, sc Scenario) (*HostPostgres, error) {
	h, ok := pm.(containerHost)
	if !ok {
		return nil, fmt.Errorf("de nephost kan geen containers op naam beheren")
	}
	return &HostPostgres{host: h, vmid: coreVMID + 1, sc: sc}, nil
}

// VMID is het vmid van core-db.
func (h *HostPostgres) VMID() int { return h.vmid }

func (h *HostPostgres) mode() string { return DBMScenarioFor(h.sc.Name) }

// Exists meldt of core-db bestaat; een Fail voor de stap database geeft een fout.
func (h *HostPostgres) Exists(ctx context.Context, name string) (bool, int, error) {
	if err := h.sc.FailureFor(StepDatabase); err != nil {
		return false, 0, err
	}
	_, ok, err := h.host.GetContainer(ctx, name)
	if err != nil || !ok {
		return false, 0, err
	}
	return true, h.vmid, nil
}

// Create maakt de container op naam aan en start hem.
func (h *HostPostgres) Create(ctx context.Context, spec PostgresSpec) error {
	if spec.Name == "" {
		spec.Name = "core-db"
	}
	if spec.Template == "" {
		spec.Template = CoreDBTemplate
	}
	err := h.host.CreateContainer(ctx, ContainerSpec{Name: spec.Name, Storage: spec.Storage, Bridge: spec.Bridge,
		DHCP: true, MemoryMB: 2048, Cores: 2, DiskGB: 16, Template: spec.Template})
	if err != nil {
		return err
	}
	return h.host.StartContainer(ctx, spec.Name)
}

// Install doet niets, behalve falen in scenario dbm-installatie-mislukt.
func (h *HostPostgres) Install(ctx context.Context, vmid int, password, coreNetwork string) error {
	if h.mode() == DBMInstallFailed {
		return fmt.Errorf("installatie van de database in container %q is mislukt", "core-db")
	}
	return nil
}

// WaitReady wacht in scenario dbm-nooit-klaar tot de time-out en geeft dan een fout.
func (h *HostPostgres) WaitReady(ctx context.Context, vmid int, timeout time.Duration) error {
	if h.mode() != DBMNeverReady {
		return nil
	}
	t := time.NewTimer(timeout)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return fmt.Errorf("time-out: de database was niet klaar binnen %s", timeout)
	}
}

// Address geeft een vast IPv4-adres (10.0.0.<vmid%100+2>) als core-db bestaat.
func (h *HostPostgres) Address(ctx context.Context, vmid int) (string, error) {
	_, ok, err := h.host.GetContainer(ctx, "core-db")
	if err != nil {
		return "", err
	}
	if !ok || vmid != h.vmid {
		return "", fmt.Errorf("container %d niet gevonden", vmid)
	}
	return fmt.Sprintf("10.0.0.%d", vmid%100+2), nil
}

// Delete verwijdert core-db.
func (h *HostPostgres) Delete(ctx context.Context, vmid int) error {
	if vmid != h.vmid {
		return fmt.Errorf("container %d niet gevonden", vmid)
	}
	return h.host.DeleteContainer(ctx, "core-db")
}
