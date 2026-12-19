package adapters

import (
	"context"
	"fmt"
	"path/filepath"
)

// FakeCeph werkt op de container-opslag van de nephost (fake-host.json in dataDir)
// en maakt daar een container met de naam van de Ceph-instantie aan.
type FakeCeph struct {
	host *PersistentFake
}

// NewFakeCeph opent de nephost in dataDir.
func NewFakeCeph(dataDir string) *FakeCeph {
	return &FakeCeph{host: NewPersistentFake(Scenario{}, filepath.Join(dataDir, FakeHostFile))}
}

func (f *FakeCeph) Exists(ctx context.Context, name string) (bool, error) {
	_, ok, err := f.host.GetContainer(ctx, name)
	return ok, err
}

// Create maakt en start de container; bestaat hij al, dan gebeurt er niets.
func (f *FakeCeph) Create(ctx context.Context, name string) error {
	ok, err := f.Exists(ctx, name)
	if err != nil || ok {
		return err
	}
	spec := ContainerSpec{Name: name, Storage: "local", Bridge: "vmbr0", DHCP: true,
		MemoryMB: 4096, Cores: 2, DiskGB: 20, Template: "local:vztmpl/debian-12-standard_12.7-1_amd64.tar.zst"}
	if err := f.host.CreateContainer(ctx, spec); err != nil {
		return fmt.Errorf("Ceph-instantie %q aanmaken is mislukt: %w", name, err)
	}
	return f.host.StartContainer(ctx, name)
}

// Access geeft de afgeleide gegevens; onbekend is een fout.
func (f *FakeCeph) Access(ctx context.Context, name string) (S3Access, error) {
	ok, err := f.Exists(ctx, name)
	if err != nil {
		return S3Access{}, err
	}
	if !ok {
		return S3Access{}, fmt.Errorf("Ceph-instantie %q bestaat niet", name)
	}
	a := DeriveS3Access(name)
	a.Endpoint = fakeCephIPv4(name)
	return a, nil
}

// Delete verwijdert de container; een onbekende naam is geen fout.
func (f *FakeCeph) Delete(ctx context.Context, name string) error {
	ok, err := f.Exists(ctx, name)
	if err != nil || !ok {
		return err
	}
	return f.host.DeleteContainer(ctx, name)
}
