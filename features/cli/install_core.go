package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/installer"
	"fosyxinstaller/features/secrets"
)

// errCoreNeedsFake is de melding op de echte adapter: er is nog geen echte Core-adapter.
var errCoreNeedsFake = errors.New("de stap 'core' werkt alleen op de nephost (--adapter fake); er is nog geen echte Core-adapter")

// withCore voegt de stap 'core' toe als laatste stap, direct na 'database'. Alleen de
// nephost wordt ondersteund; op de echte adapter geeft het errCoreNeedsFake (geen panic).
// Het wachtwoord komt uit de verwijzing in de configuratie of wordt gegenereerd en dan
// versleuteld bewaard in <datamap>/admin-password.enc (resolveCorePassword). Een
// gegenereerd wachtwoord wordt na een geslaagde stap in r.out.adminNote gezet; het
// tonen gebeurt in dispatchInstall, met de tekst van formatAdminPasswordNote.
func (r *installRun) withCore(steps []installer.Step, scenarioName string) ([]installer.Step, error) {
	if r.kind != adapters.AdapterFake {
		return nil, errCoreNeedsFake
	}
	core, err := adapters.NewFakeCore(adapters.CoreScenarioFor(scenarioName))
	if err != nil {
		return nil, err
	}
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
	onPassword := func(pw string) {
		if r.out.adminNote != nil {
			r.out.adminNote.Password = pw
			r.out.adminNote.Path = path
		}
	}
	step := installer.NewCoreStep(core, r.spec.Hostname, user, password, generated, onPassword)
	return append(steps, step), nil
}
