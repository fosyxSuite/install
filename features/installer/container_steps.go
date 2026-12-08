package installer

import (
	"context"
	"fmt"

	"fosyxinstaller/features/adapters"
)

// ContainerStopAPI is ContainerAPI plus stoppen (nodig om start-container terug te
// draaien). *adapters.FakeProxmox en *adapters.PersistentFake voldoen eraan.
type ContainerStopAPI interface {
	ContainerAPI
	StopContainer(ctx context.Context, name string) error
}

// WithContainerSteps vervangt de eerste twee stappen van steps (create-container en
// start-container, de VMID-stappen) door stappen op naam; de rest (database, ...) blijft.
// Zijn de eerste twee stappen niet StepCreateContainer en StepStartContainer, dan komt
// steps ongewijzigd terug (nooit panic).
//
//   - create-container = trackStarted(NewContainerStep(api, spec), api, spec.Name, &started)
//     met een gedeelde `started bool` (per aanroep van WithContainerSteps).
//   - start-container = Step{Name: StepStartContainer,
//     Run:   runStartContainer(ctx, api, spec.Name, started),
//     Undo:  undoStartContainer(ctx, api, spec.Name, c),
//     Check: container bestaat en Status == adapters.ContainerRunning}.
//
// Run van start-container leest `started` pas bij het uitvoeren (niet bij het bouwen).
func WithContainerSteps(steps []Step, api ContainerStopAPI, spec adapters.ContainerSpec) []Step {
	if len(steps) < 2 || steps[0].Name != StepCreateContainer || steps[1].Name != StepStartContainer {
		return steps
	}

	started := false

	createStep := trackStarted(NewContainerStep(api, spec), api, spec.Name, &started)

	startStep := Step{
		Name: StepStartContainer,
		Run: func(ctx context.Context) (Created, error) {
			return runStartContainer(ctx, api, spec.Name, started)
		},
		Undo: func(ctx context.Context, c Created) error {
			return undoStartContainer(ctx, api, spec.Name, c)
		},
		Check: func(ctx context.Context) (bool, error) {
			info, ok, err := api.GetContainer(ctx, spec.Name)
			if err != nil {
				return false, err
			}
			return ok && info.Status == adapters.ContainerRunning, nil
		},
	}

	out := make([]Step, 0, len(steps))
	out = append(out, createStep, startStep)
	out = append(out, steps[2:]...)
	return out
}

// trackStarted geeft een kopie van create (zelfde Name, Undo en Check) waarvan Run eerst
// api.GetContainer(name) leest en dan create.Run aanroept. Slaagt create.Run, dan
// zet hij *started = true als de container vóór de run niet bestond óf niet draaide
// (deze run heeft hem dus gestart, ook bij hergebruik van een gestopte container);
// anders *started = false. Faalt create.Run, dan blijft *started false. Fout en Created
// van create.Run komen ongewijzigd terug. Een fout van GetContainer negeer je (alsof de
// container niet bestond).
func trackStarted(create Step, api ContainerAPI, name string, started *bool) Step {
	inner := create.Run
	out := create
	out.Run = func(ctx context.Context) (Created, error) {
		info, ok, err := api.GetContainer(ctx, name)
		wasRunning := err == nil && ok && info.Status == adapters.ContainerRunning
		c, runErr := inner(ctx)
		if runErr != nil {
			*started = false
			return c, runErr
		}
		*started = !wasRunning
		return c, nil
	}
	return out
}

// runStartContainer is de Run van start-container. startedByRun = de create-stap
// startte de container in deze run.
//   - container bestaat niet: Created{}, fout "stap start-container mislukt: <oorzaak>; volgende stap: database"
//     (zelfde vorm als containerStepError, maar met StepStartContainer; oorzaak wikkelt
//     adapters.ErrContainerNotFound met de naam).
//   - container draait al: Created{Made: startedByRun}, nil. Geen StartContainer-aanroep.
//   - container gestopt: api.StartContainer; bij een fout Created{} en dezelfde foutvorm;
//     anders Created{Made: true}, nil.
func runStartContainer(ctx context.Context, api ContainerStopAPI, name string, startedByRun bool) (Created, error) {
	info, ok, err := api.GetContainer(ctx, name)
	if err != nil {
		return Created{}, fmt.Errorf("stap %s mislukt: %w; volgende stap: %s", StepStartContainer, err, StepDatabase)
	}
	if !ok {
		cause := fmt.Errorf("%w: %s", adapters.ErrContainerNotFound, name)
		return Created{}, fmt.Errorf("stap %s mislukt: %w; volgende stap: %s", StepStartContainer, cause, StepDatabase)
	}
	if info.Status == adapters.ContainerRunning {
		return Created{Made: startedByRun}, nil
	}
	if err := api.StartContainer(ctx, name); err != nil {
		return Created{}, fmt.Errorf("stap %s mislukt: %w; volgende stap: %s", StepStartContainer, err, StepDatabase)
	}
	return Created{Made: true}, nil
}

// undoStartContainer draait start-container terug: alleen als c.Made, de container nog
// bestaat en draait, roept hij api.StopContainer(name) aan en geeft de fout daarvan.
// In alle andere gevallen (niet Made, niet gevonden, al gestopt) nil zonder Stop-aanroep.
// Verwijderen doet de create-container-stap (undoContainer), niet deze.
func undoStartContainer(ctx context.Context, api ContainerStopAPI, name string, c Created) error {
	if !c.Made {
		return nil
	}
	info, ok, err := api.GetContainer(ctx, name)
	if err != nil || !ok || info.Status != adapters.ContainerRunning {
		return nil
	}
	return api.StopContainer(ctx, name)
}
