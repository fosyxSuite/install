package adapters

import (
	"context"
	"fmt"
)

// Core is de adapter naar Fosyx Core in de LXC-container.
//
// AANNAME: Core biedt een health-endpoint; de nep bootst dat na.
// Fouten bevatten nooit het wachtwoord.
type Core interface {
	StartCore(ctx context.Context, spec CoreSpec) error
	CreateAdmin(ctx context.Context, user, password string) error
	Health(ctx context.Context) error
}

// CoreSpec bevat wat nodig is om Core te starten.
type CoreSpec struct {
	Container string `json:"container"`
}

// Scenario's van de nep-Core.
const (
	CoreOK          = "ok"
	CoreStartFails  = "start-faalt"
	CoreAdminFails  = "admin-faalt"
	CoreHealthFails = "health-faalt"
)

// FakeCore is de nepimplementatie van Core.
type FakeCore struct {
	scenario string
}

// NewFakeCore maakt een nep-Core; leeg scenario betekent "ok".
func NewFakeCore(scenario string) (*FakeCore, error) {
	switch scenario {
	case "", CoreOK:
		return &FakeCore{scenario: CoreOK}, nil
	case CoreStartFails, CoreAdminFails, CoreHealthFails:
		return &FakeCore{scenario: scenario}, nil
	}
	return nil, fmt.Errorf("onbekend Core-scenario %q: kies ok, start-faalt, admin-faalt of health-faalt", scenario)
}

// CoreScenarioFor vertaalt een scenarionaam naar een nep-Core-scenario;
// alles wat onbekend is geeft "ok". 'gezondheid-faalt' is een alias van 'health-faalt'.
func CoreScenarioFor(name string) string {
	switch name {
	case CoreStartFails, CoreAdminFails, CoreHealthFails:
		return name
	case CoreHealthFailsAlias:
		return CoreHealthFails
	}
	return CoreOK
}

// StartCore faalt in scenario 'start-faalt'.
func (f *FakeCore) StartCore(ctx context.Context, spec CoreSpec) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if f.scenario == CoreStartFails {
		return fmt.Errorf("Fosyx Core starten in container %q is mislukt", spec.Container)
	}
	return nil
}

// CreateAdmin faalt in scenario 'admin-faalt'; de fout noemt het wachtwoord nooit.
func (f *FakeCore) CreateAdmin(ctx context.Context, user, password string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if f.scenario == CoreAdminFails {
		return fmt.Errorf("beheerder %q aanmaken is mislukt", user)
	}
	return nil
}

// Health faalt in scenario 'health-faalt'.
func (f *FakeCore) Health(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if f.scenario == CoreHealthFails {
		return fmt.Errorf("gezondheidscontrole van Fosyx Core mislukt: het health-endpoint antwoordt niet met OK")
	}
	return nil
}
