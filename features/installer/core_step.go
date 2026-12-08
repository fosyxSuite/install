package installer

import (
	"context"
	"fmt"

	"fosyxinstaller/features/adapters"
)

// coreState onthoudt binnen één Step of Core al door deze Step gestart is.
type coreState struct {
	started bool
}

// NewCoreStep bouwt de stap 'core' (Name StepCore).
// password is het beheerderswachtwoord (al bepaald via secrets.ResolveAdminPassword);
// generated = true als het gegenereerd is. Alleen dan én na een geslaagde run roept de stap
// onPassword(password) aan (onPassword mag nil zijn). Het wachtwoord wordt nergens gelogd.
// Run = runCore met een eigen *coreState, Undo = undoCore,
// Check = core.Health(ctx) == nil (fout van Health geeft false, nil).
func NewCoreStep(core adapters.Core, container, adminUser, password string, generated bool, onPassword func(string)) Step {
	st := &coreState{}
	return Step{
		Name: StepCore,
		Run: func(ctx context.Context) (Created, error) {
			c, err := runCore(ctx, core, st, container, adminUser, password)
			if err == nil && generated && onPassword != nil {
				onPassword(password)
			}
			return c, err
		},
		Undo: undoCore,
		Check: func(ctx context.Context) (bool, error) {
			return core.Health(ctx) == nil, nil
		},
	}
}

// runCore voert de stap uit:
//  1. Is st.started waar én geeft core.Health(ctx) nil: Core draait al dankzij een eerdere
//     run. return Created{Made:false}, nil en roep NIETS anders aan (geen StartCore,
//     geen CreateAdmin).
//  2. Anders core.StartCore(ctx, adapters.CoreSpec{Container: container}). Faalt dat:
//     return Created{Made:false}, coreStepError(err).
//  3. Zet st.started = true. Roep core.CreateAdmin(ctx, adminUser, password) aan, daarna
//     core.Health(ctx). Faalt een van beide: return Created{Made:true}, coreStepError(err)
//     (zo draait de installer eerdere stappen terug).
//  4. Slaagt alles: Created{Made:true}, nil.
//
// Het wachtwoord komt nooit in een foutmelding: gebruik coreStepError(err) en voeg het
// wachtwoord niet zelf toe.
func runCore(ctx context.Context, core adapters.Core, st *coreState, container, adminUser, password string) (Created, error) {
	if st.started {
		if err := core.Health(ctx); err == nil {
			return Created{Made: false}, nil
		}
	}

	if err := core.StartCore(ctx, adapters.CoreSpec{Container: container}); err != nil {
		return Created{Made: false}, coreStepError(err)
	}

	st.started = true

	if err := core.CreateAdmin(ctx, adminUser, password); err != nil {
		return Created{Made: true}, coreStepError(err)
	}

	if err := core.Health(ctx); err != nil {
		return Created{Made: true}, coreStepError(err)
	}

	return Created{Made: true}, nil
}

// undoCore doet niets en geeft nil: Core draait in de container, die de stap
// 'create-container' zelf terugdraait. Geen aanroepen naar adapters.
func undoCore(ctx context.Context, c Created) error {
	return nil
}

// coreStepError verpakt cause (met %w) als leesbare melding:
// "stap core mislukt: <oorzaak>". nil blijft nil. Gebruik StepCore als stapnaam.
func coreStepError(cause error) error {
	if cause == nil {
		return nil
	}
	return fmt.Errorf("stap %s mislukt: %w", StepCore, cause)
}
