package installer

import (
	"context"
	"fmt"
	"time"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/secrets"
)

// StepCoreDB is de naam van de stap die de PostgreSQL-container van Core maakt.
const StepCoreDB = "core-db"

// coreDBName is de containernaam van de Core-database.
const coreDBName = "core-db"

// NewCoreDBStep bouwt de stap 'core-db': PostgreSQL 16 in een eigen container.
// Bestaat de container al, dan wordt hij hergebruikt (Created{Made:false}).
func NewCoreDBStep(pg adapters.PostgresHost, store PasswordStore, installationID string, spec adapters.PostgresSpec, coreNetwork string, timeout time.Duration) Step {
	if spec.Name == "" {
		spec.Name = coreDBName
	}
	if spec.Template == "" {
		spec.Template = adapters.CoreDBTemplate
	}
	return Step{
		Name: StepCoreDB,
		Run: func(ctx context.Context) (Created, error) {
			return runCoreDB(ctx, pg, store, installationID, spec, coreNetwork, timeout)
		},
		Undo: func(ctx context.Context, c Created) error {
			return undoCoreDB(ctx, pg, store, installationID, c)
		},
		Check: func(ctx context.Context) (bool, error) {
			ok, _, err := pg.Exists(ctx, spec.Name)
			if err != nil || !ok {
				return false, nil
			}
			_, perr := store.GetDBPassword(ctx, installationID)
			return perr == nil, nil
		},
	}
}

func runCoreDB(ctx context.Context, pg adapters.PostgresHost, store PasswordStore, id string, spec adapters.PostgresSpec, network string, timeout time.Duration) (Created, error) {
	exists, _, err := pg.Exists(ctx, spec.Name)
	if err != nil {
		return Created{}, coreDBStepError(err)
	}
	if exists {
		if _, err := store.GetDBPassword(ctx, id); err != nil {
			return Created{}, coreDBStepError(fmt.Errorf("%s bestaat al maar het bewaarde wachtwoord ontbreekt; er is niets verwijderd", spec.Name))
		}
		return Created{Made: false}, nil
	}
	pw, err := secrets.GenerateDBPassword()
	if err != nil {
		return Created{}, coreDBStepError(err)
	}
	if err := store.SetDBPassword(ctx, id, pw); err != nil {
		return Created{}, coreDBStepError(err)
	}
	if err := pg.Create(ctx, spec); err != nil {
		return Created{Made: true}, coreDBStepError(err)
	}
	c := Created{Made: true, VMID: spec.VMID}
	if err := pg.Install(ctx, spec.VMID, pw, network); err != nil {
		return c, coreDBStepError(err)
	}
	if err := pg.WaitReady(ctx, spec.VMID, timeout); err != nil {
		return c, coreDBStepError(err)
	}
	return c, nil
}

func undoCoreDB(ctx context.Context, pg adapters.PostgresHost, store PasswordStore, id string, c Created) error {
	if !c.Made {
		return nil
	}
	var first error
	if c.VMID > 0 {
		first = pg.Delete(ctx, c.VMID)
	}
	name, err := secrets.DBPasswordSecretName(id)
	if err == nil {
		err = store.Delete(ctx, name)
	}
	if first == nil {
		first = err
	}
	return first
}

// coreDBStepError geeft "stap core-db mislukt: <oorzaak>"; nil blijft nil.
func coreDBStepError(cause error) error {
	if cause == nil {
		return nil
	}
	return fmt.Errorf("stap %s mislukt: %w", StepCoreDB, cause)
}

// WithCoreDBStep zet coreDB vóór StepCreateContainer. Staat die stap er niet in,
// dan wordt coreDB vooraan gezet.
func WithCoreDBStep(steps []Step, coreDB Step) []Step {
	idx := 0
	for i, s := range steps {
		if s.Name == StepCreateContainer {
			idx = i
			break
		}
	}
	out := make([]Step, 0, len(steps)+1)
	out = append(out, steps[:idx]...)
	out = append(out, coreDB)
	return append(out, steps[idx:]...)
}
