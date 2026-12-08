package installer

import (
	"context"
	"fmt"

	"fosyxinstaller/features/adapters"
)

// NewInstallSteps bouwt de stappen create → start → database op de Proxmox-adapter.
// Een stap markeert Made alleen als zijn Proxmox-aanroep slaagde; faalt CreateLXC
// (bv. omdat de container al bestond) dan is Made false en blijft die container
// van de host onaangeroerd.
//
// Undo is idempotent: ontbreekt de container al (of draait hij niet meer), dan is
// er niets te doen en geeft Undo nil, zonder Delete/Stop aan te roepen.
// Check (stap-controle): create = de container bestaat; start = hij draait.
func NewInstallSteps(pm adapters.ProxmoxClient, spec adapters.LXCSpec) []Step {
	return []Step{
		{
			Name: StepCreateContainer,
			Run: func(ctx context.Context) (Created, error) {
				if err := pm.CreateLXC(ctx, spec); err != nil {
					return Created{}, err
				}
				return Created{VMID: spec.VMID, Made: true}, nil
			},
			Undo:  undoCreate(pm),
			Check: checkContainer(pm, spec.VMID, false),
		},
		{
			Name: StepStartContainer,
			Run: func(ctx context.Context) (Created, error) {
				if err := pm.StartLXC(ctx, spec.VMID); err != nil {
					return Created{}, err
				}
				return Created{VMID: spec.VMID, Made: true}, nil
			},
			Undo:  undoStart(pm),
			Check: checkContainer(pm, spec.VMID, true),
		},
		{
			Name: StepDatabase,
			Run: func(ctx context.Context) (Created, error) {
				res, err := pm.ExecInLXC(ctx, spec.VMID, []string{adapters.DatabaseCmd})
				if err != nil {
					return Created{}, err
				}
				if res.ExitCode != 0 {
					return Created{}, fmt.Errorf("database-inrichting gaf exitcode %d", res.ExitCode)
				}
				return Created{VMID: spec.VMID, Made: false}, nil
			},
		},
	}
}

// checkContainer maakt een stap-controle: de container bestaat (mustRun false)
// of bestaat én draait (mustRun true).
func checkContainer(pm adapters.ProxmoxClient, vmid int, mustRun bool) func(context.Context) (bool, error) {
	return func(ctx context.Context) (bool, error) {
		state, exists, err := pm.StatusLXC(ctx, vmid)
		if err != nil || !exists {
			return false, err
		}
		return !mustRun || state == "running", nil
	}
}

func undoCreate(pm adapters.ProxmoxClient) func(context.Context, Created) error {
	return func(ctx context.Context, c Created) error {
		_, exists, err := pm.StatusLXC(ctx, c.VMID)
		if err != nil || !exists {
			return err
		}
		return pm.DeleteLXC(ctx, c.VMID)
	}
}

func undoStart(pm adapters.ProxmoxClient) func(context.Context, Created) error {
	return func(ctx context.Context, c Created) error {
		state, exists, err := pm.StatusLXC(ctx, c.VMID)
		if err != nil || !exists || state != "running" {
			return err
		}
		return pm.StopLXC(ctx, c.VMID)
	}
}
