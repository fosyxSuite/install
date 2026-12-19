package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/installer"
	"fosyxinstaller/features/secrets"
)

// defaultCoreDBTimeout is de standaard wachttijd tot core-db klaar is.
const defaultCoreDBTimeout = 5 * time.Minute

// coreDBTimeout leest APP_COREDB_TIMEOUT (bv. "90s"); leeg of ongeldig = defaultCoreDBTimeout.
func coreDBTimeout(getenv func(string) string) time.Duration {
	d, err := time.ParseDuration(getenv("APP_COREDB_TIMEOUT"))
	if err != nil || d <= 0 {
		return defaultCoreDBTimeout
	}
	return d
}

// postgresHost kiest de host van core-db: op de nephost de persistente nep-PostgresHost
// (core-db staat dan in fake-host.json), op de echte adapter RealPostgres (VMID = Core+1).
func (r *installRun) postgresHost(pm adapters.ProxmoxClient) (adapters.PostgresHost, error) {
	if r.kind != adapters.AdapterFake {
		return adapters.NewRealPostgres(pm, r.spec.VMID), nil
	}
	sc, err := adapters.LoadScenarioRef(r.scenario)
	if err != nil {
		return nil, err
	}
	h, err := adapters.NewHostPostgres(pm, r.spec.VMID, sc)
	if err != nil {
		return nil, err
	}
	return h, nil
}

// coreNetworkFor geeft het netwerk waaruit Core de database mag benaderen: het /24 van
// het vaste IP, of bij DHCP (nog onbekend) 0.0.0.0/0 (het wachtwoord blijft verplicht).
func coreNetworkFor(cfg installConfig) string {
	ip := strings.TrimSpace(cfg.IP)
	if cfg.DHCP || ip == "" {
		return "0.0.0.0/0"
	}
	if i := strings.Index(ip, "/"); i >= 0 {
		ip = ip[:i]
	}
	n, err := adapters.NetworkOf(ip)
	if err != nil {
		return "0.0.0.0/0"
	}
	return n
}

// plainError toont alleen de leesbare tekst, maar behoudt de keten (errors.Is).
type plainError struct {
	msg string
	err error
}

func (e *plainError) Error() string { return e.msg }
func (e *plainError) Unwrap() error { return e.err }

// plainDatabaseError haalt het technische voorvoegsel "stap core-db mislukt: " weg en
// voegt bij een time-out de hint toe. nil blijft nil.
func plainDatabaseError(err error) error {
	if err == nil {
		return nil
	}
	msg := strings.TrimPrefix(err.Error(), "stap "+installer.StepCoreDB+" mislukt: ")
	if strings.Contains(msg, "time-out") {
		msg += "; de database werd niet op tijd klaar, probeer het opnieuw"
	}
	return &plainError{msg: msg, err: err}
}

// plainDatabaseStep geeft de stap met foutmeldingen zonder technisch voorvoegsel.
func plainDatabaseStep(s installer.Step) installer.Step {
	run := s.Run
	s.Run = func(ctx context.Context) (installer.Created, error) {
		c, err := run(ctx)
		return c, plainDatabaseError(err)
	}
	return s
}

// withDatabase sluit de databasestap aan: de stap "database" wordt vervangen door de
// PostgreSQL-stap (container core-db), op dezelfde plek. Het wachtwoord gaat versleuteld
// naar de geheimenopslag onder "vm<vmid>". Op de nephost worden eerst met withContainer de
// container-stappen op naam aangesloten.
func (r *installRun) withDatabase(steps []installer.Step, pm adapters.ProxmoxClient, scenarioName string) ([]installer.Step, error) {
	if r.kind == adapters.AdapterFake {
		steps = r.withContainer(steps, pm)
	}
	pg, err := r.postgresHost(pm)
	if err != nil {
		return nil, err
	}
	service, err := secrets.NewService()
	if err != nil {
		return nil, fmt.Errorf("geheimenopslag openen is mislukt: %w", err)
	}
	store := secrets.NewRepository(r.st.db, service, nil)
	id := fmt.Sprintf("vm%d", r.spec.VMID)
	spec := adapters.PostgresSpec{VMID: r.spec.VMID + 1, Storage: r.cfg.Storage, Bridge: r.cfg.Bridge}
	step := installer.NewCoreDBStep(pg, store, id, spec, coreNetworkFor(r.cfg), coreDBTimeout(os.Getenv))
	return installer.ReplaceDatabaseStep(steps, plainDatabaseStep(step)), nil
}

// coreDSNFrom bouwt DB_DSN voor Core: BuildPostgresDSN("fosyx", wachtwoord, IPv4 van core-db).
// Geeft ook het wachtwoord terug (voor de redactie).
func (r *installRun) coreDSNFrom(ctx context.Context, pm adapters.ProxmoxClient, store *secrets.Repository) (string, string, error) {
	pg, err := r.postgresHost(pm)
	if err != nil {
		return "", "", err
	}
	pw, err := store.GetDBPassword(ctx, fmt.Sprintf("vm%d", r.spec.VMID))
	if err != nil {
		return "", "", fmt.Errorf("databasewachtwoord niet gevonden: %w", err)
	}
	addr, err := pg.Address(ctx, r.spec.VMID+1)
	if err != nil {
		return "", "", err
	}
	return adapters.BuildPostgresDSN("fosyx", pw, addr), pw, nil
}

// lazyDSN bepaalt DB_DSN op het moment dat Core start (nephost; zie adapters.EnvCore).
func (r *installRun) lazyDSN(ctx context.Context) (string, error) {
	sc, err := adapters.LoadScenarioRef(r.scenario)
	if err != nil {
		return "", err
	}
	set, err := adapters.NewSetSSH(r.kind, sc, r.real, r.ro.SSH)
	if err != nil {
		return "", err
	}
	service, err := secrets.NewService()
	if err != nil {
		return "", fmt.Errorf("geheimenopslag openen is mislukt: %w", err)
	}
	dsn, pw, err := r.coreDSNFrom(ctx, set.Proxmox, secrets.NewRepository(r.st.db, service, nil))
	if err != nil {
		return "", errors.New(r.out.redact.Redact(err.Error()))
	}
	r.out.redact.Add(pw, dsn)
	return dsn, nil
}
