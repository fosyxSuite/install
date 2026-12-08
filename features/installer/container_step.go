package installer

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"fosyxinstaller/features/adapters"
)

// ErrContainerMismatch: er bestaat al een container met deze naam maar met andere instellingen.
var ErrContainerMismatch = errors.New("container bestaat al met andere instellingen")

// ContainerAPI is wat de containerstap van de adapter nodig heeft
// (*adapters.FakeProxmox voldoet eraan).
type ContainerAPI interface {
	GetContainer(ctx context.Context, name string) (adapters.ContainerInfo, bool, error)
	CreateContainer(ctx context.Context, spec adapters.ContainerSpec) error
	StartContainer(ctx context.Context, name string) error
	DeleteContainer(ctx context.Context, name string) error
}

// NewContainerStep bouwt de stap 'container aanmaken' (Name StepCreateContainer).
// Run = runContainer, Undo (Rollback) = undoContainer, Check = container bestaat en draait.
func NewContainerStep(api ContainerAPI, spec adapters.ContainerSpec) Step {
	return Step{
		Name: StepCreateContainer,
		Run: func(ctx context.Context) (Created, error) {
			return runContainer(ctx, api, spec)
		},
		Undo: func(ctx context.Context, c Created) error {
			return undoContainer(ctx, api, spec.Name, c)
		},
		Check: func(ctx context.Context) (bool, error) {
			info, ok, err := api.GetContainer(ctx, spec.Name)
			if err != nil || !ok {
				return false, err
			}
			return sameContainerSettings(info.Spec, spec) && info.Status == adapters.ContainerRunning, nil
		},
	}
}

// sameContainerSettings vergelijkt naam, opslag, bridge, DHCP, IP, gateway,
// geheugen, cores en schijf. Het sjabloon telt NIET mee. Pure functie.
func sameContainerSettings(a, b adapters.ContainerSpec) bool {
	return a.Name == b.Name &&
		a.Storage == b.Storage &&
		a.Bridge == b.Bridge &&
		a.DHCP == b.DHCP &&
		a.IP == b.IP &&
		a.Gateway == b.Gateway &&
		a.MemoryMB == b.MemoryMB &&
		a.Cores == b.Cores &&
		a.DiskGB == b.DiskGB
}

// containerStepError verpakt cause met stapnaam StepCreateContainer en de
// volgende stap StepDatabase, bv. "stap create-container mislukt: <oorzaak>; volgende stap: database".
func containerStepError(cause error) error {
	if cause == nil {
		return nil
	}
	return fmt.Errorf("stap %s mislukt: %w; volgende stap: %s", StepCreateContainer, cause, StepDatabase)
}

// startStepError is containerStepError voor een mislukte start: noemt start-container.
func startStepError(cause error) error {
	return fmt.Errorf("stap %s mislukt: %w; volgende stap: %s", StepStartContainer, cause, StepDatabase)
}

// mismatchError geeft een fout die ErrContainerMismatch omwikkelt, de
// containernaam noemt en welke instellingen verschillen.
func mismatchError(have, want adapters.ContainerSpec) error {
	var verschillen []string
	vergelijk := func(veld, h, w string) {
		if h != w {
			verschillen = append(verschillen, fmt.Sprintf("%s: %s ≠ %s", veld, h, w))
		}
	}
	vergelijk("opslag", have.Storage, want.Storage)
	vergelijk("bridge", have.Bridge, want.Bridge)
	vergelijk("dhcp", fmt.Sprint(have.DHCP), fmt.Sprint(want.DHCP))
	vergelijk("ip", have.IP, want.IP)
	vergelijk("gateway", have.Gateway, want.Gateway)
	vergelijk("geheugen", fmt.Sprint(have.MemoryMB), fmt.Sprint(want.MemoryMB))
	vergelijk("cores", fmt.Sprint(have.Cores), fmt.Sprint(want.Cores))
	vergelijk("schijf", fmt.Sprint(have.DiskGB), fmt.Sprint(want.DiskGB))
	return fmt.Errorf("container %s: %w (%s)", want.Name, ErrContainerMismatch, strings.Join(verschillen, ", "))
}

// runContainer hergebruikt een gelijke container (start hem als hij gestopt is),
// weigert een afwijkende, en maakt anders aan + start. Faalt Start na een eigen
// Create, dan wordt de net aangemaakte container direct verwijderd.
func runContainer(ctx context.Context, api ContainerAPI, spec adapters.ContainerSpec) (Created, error) {
	info, ok, err := api.GetContainer(ctx, spec.Name)
	if err != nil {
		return Created{}, containerStepError(err)
	}
	if ok {
		if !sameContainerSettings(info.Spec, spec) {
			return Created{Made: false}, containerStepError(mismatchError(info.Spec, spec))
		}
		if info.Status != adapters.ContainerRunning {
			if err := api.StartContainer(ctx, spec.Name); err != nil {
				return Created{Made: false}, startStepError(err)
			}
		}
		return Created{Made: false}, nil
	}
	if err := api.CreateContainer(ctx, spec); err != nil {
		return Created{}, containerStepError(err)
	}
	if err := api.StartContainer(ctx, spec.Name); err != nil {
		if delErr := api.DeleteContainer(ctx, spec.Name); delErr != nil {
			return Created{Made: true}, startStepError(fmt.Errorf("%w (opruimen mislukt: %v)", err, delErr))
		}
		return Created{Made: false}, startStepError(err)
	}
	return Created{Made: true}, nil
}

// undoContainer verwijdert de container alleen als c.Made waar is en hij nog bestaat.
func undoContainer(ctx context.Context, api ContainerAPI, name string, c Created) error {
	if !c.Made {
		return nil
	}
	_, ok, err := api.GetContainer(ctx, name)
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}
	return api.DeleteContainer(ctx, name)
}
