package cli

import (
	"fmt"
	"os"
	"time"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/installer"
	"fosyxinstaller/features/secrets"
)

// defaultDBMTimeout is de standaard wachttijd tot de database klaar is.
const defaultDBMTimeout = 5 * time.Minute

// dbmTimeout leest APP_DBM_TIMEOUT (bv. "90s"); leeg of ongeldig = defaultDBMTimeout.
func dbmTimeout(getenv func(string) string) time.Duration {
	d, err := time.ParseDuration(getenv("APP_DBM_TIMEOUT"))
	if err != nil || d <= 0 {
		return defaultDBMTimeout
	}
	return d
}

// withDatabase sluit de databasestap aan op de nep-DBM van het scenario. Alleen voor
// de nep-adapter; er is nog geen echte FosyxDBM-adapter, daar blijven de stappen gelijk.
// Het wachtwoord gaat versleuteld naar de geheimenopslag onder "vm<vmid>".
// Eerst worden met withContainer de container-stappen op naam aangesloten, zodat
// install.go niet verandert.
func (r *installRun) withDatabase(steps []installer.Step, pm adapters.ProxmoxClient, scenarioName string) ([]installer.Step, error) {
	if r.kind != adapters.AdapterFake {
		return steps, nil
	}
	steps = r.withContainer(steps, pm)
	dbm, err := adapters.NewFakeDBM(adapters.DBMScenarioFor(scenarioName))
	if err != nil {
		return nil, err
	}
	service, err := secrets.NewService()
	if err != nil {
		return nil, fmt.Errorf("geheimenopslag openen is mislukt: %w", err)
	}
	store := secrets.NewRepository(r.st.db, service, nil)
	id := fmt.Sprintf("vm%d", r.spec.VMID)
	db := installer.NewDatabaseStep(dbm, store, id, r.spec.Hostname, dbmTimeout(os.Getenv))
	return installer.WithDatabaseStep(steps, pm, r.spec.VMID, db), nil
}
