package installer

import (
	"context"
	"fmt"
	"strings"
	"time"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/secrets"
)

// PasswordStore is wat de databasestap van de geheimenopslag nodig heeft
// (*secrets.Repository voldoet eraan: SetDBPassword, GetDBPassword, Delete).
// GetDBPassword geeft secrets.ErrSecretNotFound als er nog geen wachtwoord is.
type PasswordStore interface {
	SetDBPassword(ctx context.Context, installationID, password string) error
	GetDBPassword(ctx context.Context, installationID string) (string, error)
	Delete(ctx context.Context, name string) error
}

// NewDatabaseStep bouwt de stap 'database' (Name StepDatabase).
// Run = runDatabase, Undo = undoDatabase, Check = wachtwoord bewaard en WaitReady slaagt.
func NewDatabaseStep(dbm adapters.DBM, store PasswordStore, installationID, container string, timeout time.Duration) Step {
	return Step{
		Name: StepDatabase,
		Run: func(ctx context.Context) (Created, error) {
			return runDatabase(ctx, dbm, store, installationID, container, timeout)
		},
		Undo: func(ctx context.Context, c Created) error {
			return undoDatabase(ctx, store, installationID, c)
		},
		Check: func(ctx context.Context) (bool, error) {
			if _, err := store.GetDBPassword(ctx, installationID); err != nil {
				return false, nil
			}
			return dbm.WaitReady(ctx, timeout) == nil, nil
		},
	}
}

// runDatabase voert de stap uit:
//  1. Bestaat er al een bewaard wachtwoord (store.GetDBPassword zonder fout) én
//     geeft dbm.WaitReady(ctx, timeout) nil, dan is de database klaar:
//     return Created{Made:false}, nil en roep NIETS anders aan (geen nieuw wachtwoord,
//     geen InstallYugabyte).
//  2. Anders: haal het bewaarde wachtwoord op, of genereer er een met
//     secrets.GenerateDBPassword en bewaar het met store.SetDBPassword
//     (versleuteld). Mislukt bewaren: return Created{}, databaseStepError(err).
//  3. Roep dbm.InstallYugabyte(ctx, adapters.DBMSpec{Container: container, Password: pw}) aan,
//     daarna dbm.WaitReady(ctx, timeout).
//  4. Slaagt dat: Created{Made: true}, nil. Faalt een van beide: Created{Made: true}
//     als DEZE run het wachtwoord bewaarde (zo ruimt het terugdraaien het op),
//     anders Created{Made:false}; de fout is databaseStepError(err).
//
// Het wachtwoord komt nooit in een foutmelding.
func runDatabase(ctx context.Context, dbm adapters.DBM, store PasswordStore, installationID, container string, timeout time.Duration) (Created, error) {
	pw, getErr := store.GetDBPassword(ctx, installationID)
	if getErr == nil && dbm.WaitReady(ctx, timeout) == nil {
		return Created{Made: false}, nil
	}

	saved := false
	if getErr != nil {
		generated, err := secrets.GenerateDBPassword()
		if err != nil {
			return Created{}, databaseStepError(err)
		}
		if err := store.SetDBPassword(ctx, installationID, generated); err != nil {
			return Created{}, databaseStepError(err)
		}
		pw = generated
		saved = true
	}

	if err := dbm.InstallYugabyte(ctx, adapters.DBMSpec{Container: container, Password: pw}); err != nil {
		return Created{Made: saved}, databaseStepError(err)
	}
	if err := dbm.WaitReady(ctx, timeout); err != nil {
		return Created{Made: saved}, databaseStepError(err)
	}
	return Created{Made: true}, nil
}

// undoDatabase verwijdert het bewaarde wachtwoord (via store.Delete met
// secrets.DBPasswordSecretName(installationID)) alleen als c.Made waar is.
// Bij !c.Made: niets doen en nil teruggeven.
func undoDatabase(ctx context.Context, store PasswordStore, installationID string, c Created) error {
	if !c.Made {
		return nil
	}
	name, err := secrets.DBPasswordSecretName(installationID)
	if err != nil {
		return err
	}
	return store.Delete(ctx, name)
}

// databaseStepError verpakt cause (met %w) als leesbare melding:
// "stap database mislukt: <oorzaak>". Bevat de oorzaak "time-out", dan komt erachter
// "; de database werd niet op tijd klaar, probeer het opnieuw". nil blijft nil.
// Gebruik StepDatabase als stapnaam.
func databaseStepError(cause error) error {
	if cause == nil {
		return nil
	}
	hint := ""
	if strings.Contains(cause.Error(), "time-out") {
		hint = "; de database werd niet op tijd klaar, probeer het opnieuw"
	}
	return fmt.Errorf("stap %s mislukt: %w%s", StepDatabase, cause, hint)
}
