package installer

import (
	"context"
	"errors"
	"fmt"
	"time"

	"fosyxinstaller/features/adapters"
)

// Stapnamen van de automatische flow.
const (
	StepTemplate = "template" // Debian 12-template downloaden (of overslaan als het er is)
	StepNetwork  = "network"  // DHCP en geen IPv6 controleren
	StepHealth   = "health"   // wachten tot Core op /health antwoordt
)

// HealthTimeout is de maximale wachttijd op een groene /health.
const HealthTimeout = 120 * time.Second

// HealthInterval is de pauze tussen twee gezondheidscontroles.
const HealthInterval = 2 * time.Second

// NewTemplateStep bouwt de stap 'template' (Name StepTemplate).
//   - Run: present true: niets doen, Created{Made:false}, nil. Anders
//     api.DownloadTemplate(ctx, storage, file); een fout geeft Created{} en
//     fmt.Errorf("template downloaden mislukt: %w", err); succes geeft Created{Made:true}.
//   - Undo: alleen als c.Made: api.DeleteTemplate(ctx, TemplateVolID(storage)); anders nil
//     (een template dat er al stond blijft onaangeroerd).
//   - Check: api.HostFacts(ctx) en true als TemplateVolID(storage) in Templates staat;
//     een fout geeft false, nil.
func NewTemplateStep(api adapters.HostFactsAPI, storage, file string, present bool) Step {
	volID := TemplateVolID(storage)
	return Step{
		Name: StepTemplate,
		Run: func(ctx context.Context) (Created, error) {
			if present {
				return Created{Made: false}, nil
			}
			if _, err := api.DownloadTemplate(ctx, storage, file); err != nil {
				return Created{}, fmt.Errorf("template downloaden mislukt: %w", err)
			}
			return Created{Made: true}, nil
		},
		Undo: func(ctx context.Context, c Created) error {
			if !c.Made {
				return nil
			}
			return api.DeleteTemplate(ctx, volID)
		},
		Check: func(ctx context.Context) (bool, error) {
			f, err := api.HostFacts(ctx)
			if err != nil {
				return false, nil
			}
			for _, t := range f.Templates {
				if t == volID {
					return true, nil
				}
			}
			return false, nil
		},
	}
}

// NewNetworkStep bouwt de stap 'network' (Name StepNetwork), zonder Undo.
//   - Run: chk.CheckNetwork(ctx, name). Een fout: Created{}, fmt.Errorf("netwerk controleren mislukt: %w", err).
//     Is !DHCP: fout "netwerk: de container gebruikt geen DHCP". Is er een IPv6-adres
//     of !IPv6Disabled: fout "netwerk: IPv6 staat aan in de container" (noem een
//     gevonden adres niet in de melding). Anders Created{}, nil.
//   - Check: dezelfde controle; true als er geen fout is, anders false, nil.
func NewNetworkStep(chk adapters.NetworkChecker, name string) Step {
	run := func(ctx context.Context) (Created, error) {
		st, err := chk.CheckNetwork(ctx, name)
		if err != nil {
			return Created{}, fmt.Errorf("netwerk controleren mislukt: %w", err)
		}
		if !st.DHCP {
			return Created{}, errors.New("netwerk: de container gebruikt geen DHCP")
		}
		if !st.IPv6Disabled || len(st.IPv6Addrs) > 0 {
			return Created{}, errors.New("netwerk: IPv6 staat aan in de container")
		}
		return Created{}, nil
	}
	return Step{
		Name: StepNetwork,
		Run:  run,
		Check: func(ctx context.Context) (bool, error) {
			_, err := run(ctx)
			return err == nil, nil
		},
	}
}

// NewHealthStep bouwt de stap 'health' (Name StepHealth), zonder Undo.
// Run roept core.Health(ctx) aan tot die nil geeft. Na een fout wacht hij
// HealthInterval via sleep(HealthInterval) en telt die tijd op (geen time.Now:
// de som van de pauzes is de verstreken tijd). Is de som >= timeout en is Health nog
// niet groen: Created{}, fout "gezondheidscontrole mislukt: Core antwoordt niet binnen
// <timeout in seconden> seconden: <laatste fout>". Stopt ctx eerder, geef ctx.Err().
// Check: core.Health(ctx) == nil (fout geeft false, nil).
func NewHealthStep(core adapters.Core, timeout time.Duration, sleep func(time.Duration)) Step {
	run := func(ctx context.Context) (Created, error) {
		var verstreken time.Duration
		for {
			if err := ctx.Err(); err != nil {
				return Created{}, err
			}
			err := core.Health(ctx)
			if err == nil {
				return Created{}, nil
			}
			if ctxErr := ctx.Err(); ctxErr != nil {
				return Created{}, ctxErr
			}
			if verstreken >= timeout {
				return Created{}, fmt.Errorf("gezondheidscontrole mislukt: Core antwoordt niet binnen %d seconden: %w", int(timeout/time.Second), err)
			}
			sleep(HealthInterval)
			verstreken += HealthInterval
		}
	}
	return Step{
		Name: StepHealth,
		Run:  run,
		Check: func(ctx context.Context) (bool, error) {
			return core.Health(ctx) == nil, nil
		},
	}
}

// InsertAfter zet s direct na de stap met naam after. Bestaat die niet, dan komt s
// aan het einde. Geeft een nieuwe slice (steps blijft ongewijzigd).
func InsertAfter(steps []Step, after string, s Step) []Step {
	out := make([]Step, 0, len(steps)+1)
	inserted := false
	for _, st := range steps {
		out = append(out, st)
		if st.Name == after && !inserted {
			out = append(out, s)
			inserted = true
		}
	}
	if !inserted {
		out = append(out, s)
	}
	return out
}
