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

// dbmAdapter kiest de DBM: de nep-DBM van het scenario, of op de echte adapter RealDBM
// (YugabyteDB in de container via pm; offline met het archief uit de bundel).
func (r *installRun) dbmAdapter(pm adapters.ProxmoxClient, scenarioName string) (adapters.DBM, error) {
	if r.kind != adapters.AdapterFake {
		return adapters.NewRealDBM(pm, r.spec.VMID, r.art.DBM), nil
	}
	dbm, err := adapters.NewFakeDBM(adapters.DBMScenarioFor(scenarioName))
	if err != nil {
		return nil, err
	}
	return dbm, nil
}

// withDatabase sluit de databasestap aan. Het wachtwoord gaat versleuteld naar de
// geheimenopslag onder "vm<vmid>". Op de nephost worden eerst met withContainer de
// container-stappen op naam aangesloten.
func (r *installRun) withDatabase(steps []installer.Step, pm adapters.ProxmoxClient, scenarioName string) ([]installer.Step, error) {
	if r.kind == adapters.AdapterFake {
		steps = r.withContainer(steps, pm)
	}
	dbm, err := r.dbmAdapter(pm, scenarioName)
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
