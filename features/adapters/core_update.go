package adapters

import (
	"context"
	"fmt"
)

// CoreUpdater is de adapter om een bestaande Fosyx Core bij te werken:
// momentopname van de container, bijwerken, gezondheidscontrole en terugzetten.
//
// AANNAME: de echte implementatie bestaat nog niet; alleen de nephost.
type CoreUpdater interface {
	CurrentVersion(ctx context.Context) (string, error)
	LatestVersion(ctx context.Context) (string, error)
	// Snapshot maakt een momentopname van de container en geeft het id terug.
	Snapshot(ctx context.Context) (string, error)
	Upgrade(ctx context.Context, version string) error
	// Health is dezelfde gezondheidscontrole als die van Core zelf (Core.Health).
	Health(ctx context.Context) error
	// Restore zet de container terug naar de momentopname.
	Restore(ctx context.Context, snapshot string) error
}

// Versies van de nephost.
const (
	FakeCoreCurrent = "1.0.0"
	FakeCoreLatest  = "1.1.0"
)

// FakeCoreUpdater is de nepimplementatie. Scenario 'health-faalt': de
// gezondheidscontrole faalt zodra de nieuwe versie draait.
type FakeCoreUpdater struct {
	version  string
	scenario string
}

// NewFakeCoreUpdater maakt een nep-updater op versie FakeCoreCurrent.
func NewFakeCoreUpdater(scenario string) *FakeCoreUpdater {
	return &FakeCoreUpdater{version: FakeCoreCurrent, scenario: CoreScenarioFor(scenario)}
}

func (f *FakeCoreUpdater) CurrentVersion(ctx context.Context) (string, error) {
	return f.version, ctx.Err()
}

func (f *FakeCoreUpdater) LatestVersion(ctx context.Context) (string, error) {
	return FakeCoreLatest, ctx.Err()
}

func (f *FakeCoreUpdater) Snapshot(ctx context.Context) (string, error) {
	return "snap-" + f.version, ctx.Err()
}

func (f *FakeCoreUpdater) Upgrade(ctx context.Context, version string) error {
	f.version = version
	return ctx.Err()
}

func (f *FakeCoreUpdater) Health(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if f.scenario == CoreHealthFails && f.version != FakeCoreCurrent {
		return fmt.Errorf("gezondheidscontrole van Fosyx Core mislukt: het health-endpoint antwoordt niet met OK")
	}
	return nil
}

func (f *FakeCoreUpdater) Restore(ctx context.Context, snapshot string) error {
	f.version = snapshot[len("snap-"):]
	return ctx.Err()
}
