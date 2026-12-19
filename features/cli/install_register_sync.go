package cli

import (
	"context"
	"fmt"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/hosts"
	"fosyxinstaller/features/installer"
)

// withLocalRegister geeft een kopie van step waarvan Run na een geslaagde registratie
// (aangemaakt of overgeslagen) het lokale hostregister bijwerkt via sync. Mislukt Run,
// dan wordt sync niet aangeroepen en blijft de status 'onbekend'.
func withLocalRegister(step installer.Step, sync func(ctx context.Context) error) installer.Step {
	inner := step.Run
	step.Run = func(ctx context.Context) (installer.Created, error) {
		created, err := inner(ctx)
		if err != nil {
			return created, err
		}
		if err := sync(ctx); err != nil {
			return created, fmt.Errorf("stap %s: lokaal hostregister bijwerken mislukt: %w", installer.StepRegisterHost, err)
		}
		return created, nil
	}
	return step
}

// localHostSync geeft de sync-functie: precies één record voor de host, status 'verbonden',
// zonder tokengeheim.
func (r *installRun) localHostSync(spec installer.RegisterSpec) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		repo := hosts.NewRepository(r.st.db, nil)
		_, err := repo.EnsureConnected(ctx, hosts.ConnectedSpec{
			Name: spec.Name, Address: spec.Address, Port: spec.Port, TokenID: adapters.CoreTokenID,
		})
		return err
	}
}
