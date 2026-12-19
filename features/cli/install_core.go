package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/installer"
	"fosyxinstaller/features/secrets"
)

// withCore voegt de stap 'core' toe als laatste stap, direct na 'database'.
// Op de nephost is het adapters.FakeCore (omhuld door adapters.EnvCore, die DB_DSN naar
// fake-core-env.json in de datamap schrijft); op de echte adapter buildRealCore (pakket
// ophalen en sha256 controleren, nog vóór er iets op de host verandert: een fout hier
// stopt `install` met exitcode 1 voordat een stap draait).
// Het wachtwoord komt uit de verwijzing in de configuratie of wordt gegenereerd en dan
// versleuteld bewaard in <datamap>/admin-password.enc (resolveCorePassword). Een
// gegenereerd wachtwoord wordt na een geslaagde stap in r.out.adminNote gezet; het
// tonen gebeurt in dispatchInstall, met de tekst van formatAdminPasswordNote.
// Implementeert de Core-adapter adapters.CoreAddresser, dan zet hij ook adminNote.CoreIPv4
// (voor het slotoverzicht in dispatchInstall).
// In de automatische flow (r.auto) volgt daarna de stap 'health' (max. 120 s wachten).
// Als allerlaatste komt (indien aan) de stap 'register-host' (zie registerSteps).
func (r *installRun) withCore(steps []installer.Step, scenarioName string) ([]installer.Step, error) {
	service, err := secrets.NewService()
	if err != nil {
		return nil, fmt.Errorf("geheimenopslag openen is mislukt: %w", err)
	}
	path := filepath.Join(r.st.dir, adminPasswordFile)
	password, generated, err := resolveCorePassword(service, r.cfg.Admin.PasswordRef, path, os.Getenv, os.ReadFile)
	if err != nil {
		return nil, err
	}
	r.out.redact.Add(password)
	user := strings.TrimSpace(r.cfg.Admin.Username)
	if user == "" {
		user = "admin"
	}
	core, err := r.coreAdapter(scenarioName, user, password)
	if err != nil {
		return nil, err
	}
	if addr, ok := core.(adapters.CoreAddresser); ok && r.out.adminNote != nil {
		r.out.adminNote.CoreIPv4 = addr.IPv4
	}
	onPassword := func(pw string) {
		if r.out.adminNote != nil {
			r.out.adminNote.Password = pw
			r.out.adminNote.Path = path
		}
	}
	step := installer.NewCoreStep(core, r.spec.Hostname, user, password, generated, onPassword)
	steps = append(steps, step)
	if r.auto {
		steps = append(steps, installer.NewHealthStep(core, installer.HealthTimeout, time.Sleep))
	}
	extra, err := r.registerSteps(core, user, password)
	if err != nil {
		return nil, err
	}
	return append(steps, extra...), nil
}

// coreAdapter kiest de Core-adapter: op de nephost adapters.NewFakeCore(CoreScenarioFor(scenarioName))
// omhuld door adapters.EnvCore; anders buildRealCore.
func (r *installRun) coreAdapter(scenarioName, user, password string) (adapters.Core, error) {
	if r.kind == adapters.AdapterFake {
		fc, err := adapters.NewFakeCore(adapters.CoreScenarioFor(scenarioName))
		if err != nil {
			return nil, err
		}
		return &adapters.EnvCore{Core: fc, Dir: r.st.dir, DSN: r.lazyDSN}, nil
	}
	return r.buildRealCore(scenarioName, user, password)
}
