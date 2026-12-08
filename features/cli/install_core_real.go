package cli

import (
	"context"
	"crypto/rand"
	"fmt"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/secrets"
)

// buildRealCore geeft de echte Core-adapter, lazy gebouwd (zie lazyCore): het pakket komt
// uit r.art (al opgehaald door prepareReal, uit GitHub of de bundel), de DSN uit het
// databasegeheim van stap 'database' en de vaste databasedefinitie in adapters/dbdef.go.
func (r *installRun) buildRealCore(scenarioName, user, password string) (adapters.Core, error) {
	return &lazyCore{build: func() (adapters.Core, error) { return r.makeRealCore(user, password) }}, nil
}

// makeRealCore maakt de RealCore met env-bestand-inhoud; geheimen gaan naar r.out.redact.
func (r *installRun) makeRealCore(user, password string) (adapters.Core, error) {
	ctx := context.Background()
	sc, err := adapters.LoadScenarioRef(r.scenario)
	if err != nil {
		return nil, err
	}
	set, err := adapters.NewSetSSH(r.kind, sc, r.real, r.ro.SSH)
	if err != nil {
		return nil, err
	}
	service, err := secrets.NewService()
	if err != nil {
		return nil, fmt.Errorf("geheimenopslag openen is mislukt: %w", err)
	}
	store := secrets.NewRepository(r.st.db, service, nil)
	dbPassword, err := store.GetDBPassword(ctx, fmt.Sprintf("vm%d", r.spec.VMID))
	if err != nil {
		return nil, fmt.Errorf("databasewachtwoord niet gevonden: %w", err)
	}
	dsn := adapters.BuildDBDSN(r.spec.Hostname, dbPassword)
	jwtSecret, err := adapters.NewJWTSecret(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("JWT-geheim maken is mislukt: %w", err)
	}
	env := adapters.CoreEnv{Port: 8080, JWTSecret: jwtSecret, DBDSN: dsn, AdminUser: user, AdminPassword: password}
	if err := adapters.ValidateCoreEnv(env); err != nil {
		return nil, err
	}
	r.out.redact.Add(jwtSecret, dsn, dbPassword)
	return adapters.NewRealCore(set.Proxmox, r.art.Core, env).WithVMID(r.spec.VMID), nil
}
