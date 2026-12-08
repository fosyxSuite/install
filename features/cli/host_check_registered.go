package cli

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/hosts"
	"fosyxinstaller/features/secrets"
	"fosyxinstaller/platform"
)

// loadRegisteredHost opent de database (zoals openHostRepo in host.go: platform.OpenDB, platform.Migrate,
// secrets.NewService) en geeft de host met deze naam (hosts.Repository.Get) plus het geheim in leesbare
// vorm (secrets.Repository.Reveal(ctx, host.SecretName)). Sluit de database altijd. Onbekende host:
// de fout van Get ongewijzigd (hosts.ErrHostNotFound). Andere fouten: wikkel met hosts.ErrHostStore
// (fmt.Errorf("%w: %v", ...)). Het geheim komt in geen enkele fouttekst.
func loadRegisteredHost(ctx context.Context, dbPath, name string) (hosts.Host, []byte, error) {
	db, err := platform.OpenDB("sqlite:" + dbPath)
	if err != nil {
		return hosts.Host{}, nil, fmt.Errorf("%w: %v", hosts.ErrHostStore, err)
	}
	defer db.Close()

	if err := platform.Migrate(db); err != nil {
		return hosts.Host{}, nil, fmt.Errorf("%w: %v", hosts.ErrHostStore, err)
	}

	service, err := secrets.NewService()
	if err != nil {
		return hosts.Host{}, nil, fmt.Errorf("%w: %v", hosts.ErrHostStore, err)
	}

	secretRepo := secrets.NewRepository(db, service, nil)
	hostRepo := hosts.NewRepository(db, secretRepo)

	host, err := hostRepo.Get(ctx, name)
	if err != nil {
		if errors.Is(err, hosts.ErrHostNotFound) {
			return hosts.Host{}, nil, err
		}
		return hosts.Host{}, nil, fmt.Errorf("%w: %v", hosts.ErrHostStore, err)
	}

	secret, err := secretRepo.Reveal(ctx, host.SecretName)
	if err != nil {
		return hosts.Host{}, nil, fmt.Errorf("%w: %v", hosts.ErrHostStore, err)
	}

	return host, secret, nil
}

// realConfigFor maakt de adapterconfiguratie van een geregistreerde host.
func realConfigFor(h hosts.Host, secret []byte) adapters.RealConfig {
	return adapters.RealConfig{
		Address: net.JoinHostPort(h.Address, strconv.Itoa(h.Port)), Node: "pve",
		TokenID: h.TokenID, Secret: string(secret),
	}
}

// checkRegisteredHost controleert de geregistreerde host `name`: scenario laden, host en geheim
// ophalen, de adapter bouwen en hosts.CheckHost aanroepen.
func checkRegisteredHost(cmd command, kind, scenario, name string, asJSON bool, out output) int {
	sc, err := adapters.LoadScenarioRef(scenario)
	if err != nil {
		return out.adapterError(err)
	}
	return runLogged(cmd, out, func(out output, dbPath string) int {
		ctx := context.Background()
		host, secret, err := loadRegisteredHost(ctx, dbPath, name)
		if err != nil {
			return out.failure(exitFailure, hostFailure(err, name, out.msg))
		}
		out.redact.Add(secretValueTexts(secret)...)
		if kind != adapters.AdapterFake && host.AuthType != hosts.AuthToken {
			return out.failure(exitFailure, fmt.Sprintf(out.msg["hostCheckSSH"], name))
		}
		set, err := adapters.NewSet(kind, sc, realConfigFor(host, secret))
		if err != nil {
			return out.adapterError(err)
		}
		return reportRegisteredCheck(hosts.CheckHost(ctx, set.Proxmox), name, asJSON, out)
	})
}

// reportRegisteredCheck toont het rapport (tabel of JSON-lijst) en geeft de exitcode: 1 bij een mislukte
// controle (met "Wat u kunt doen" op stderr), anders 0 (waarschuwingen tellen als 0).
func reportRegisteredCheck(report hosts.HostReport, name string, asJSON bool, out output) int {
	checks := make([]hosts.Check, 0, len(report.Checks))
	for _, c := range report.Checks {
		c.Message, c.Advice = out.redact.Redact(c.Message), out.redact.Redact(c.Advice)
		checks = append(checks, c)
	}
	var code int
	if asJSON {
		code = out.json(checks)
	} else {
		code = out.text(formatHostChecks(checks, out.msg))
	}
	if code != exitOK {
		return code
	}
	if report.Outcome == hosts.OutcomeFail {
		text := fmt.Sprintf(out.msg["hostCheckFailed"], name) + "\n" + hostCheckAdvice(checks, out.msg)
		return out.failure(exitFailure, text)
	}
	return exitOK
}
