package cli

import (
	"context"
	"fmt"
	"os"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/hosts"
)

// runPreflight voert `app preflight --host NAAM` uit.
func runPreflight(cmd command, args []string, opts adapters.GlobalOptions, out output) int {
	name, err := parsePreflightArgs(args)
	if err != nil {
		return out.failure(exitUsage, fmt.Sprintf(out.msg["preflightArgs"], err))
	}
	kind, err := adapters.ParseAdapterKind(firstNonEmpty(opts.Adapter, os.Getenv(adapters.EnvAdapter)))
	if err != nil {
		return out.adapterError(err)
	}
	sc, err := adapters.LoadScenarioRef(firstNonEmpty(opts.Scenario, os.Getenv(adapters.EnvScenario)))
	if err != nil {
		return out.adapterError(err)
	}
	if kind == adapters.AdapterFake {
		if sc, err = applyFakeSystem(sc, os.Getenv); err != nil {
			return out.failure(exitUsage, err.Error())
		}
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
		return reportPreflight(hosts.Preflight(ctx, set.Proxmox), name, opts.JSON, out)
	})
}

// reportPreflight toont tabel of JSON-lijst; exitcode 1 (met melding op stderr) bij minstens één fout.
func reportPreflight(checks []hosts.PreflightCheck, name string, asJSON bool, out output) int {
	var code int
	if asJSON {
		code = out.json(toPreflightItems(checks, out.redact.Redact))
	} else {
		items := make([]hosts.PreflightCheck, 0, len(checks))
		for _, c := range checks {
			c.Message = out.redact.Redact(c.Message)
			items = append(items, c)
		}
		code = out.text(formatPreflightChecks(items, out.msg))
	}
	if code != exitOK {
		return code
	}
	if hosts.HasError(checks) {
		return out.failure(exitFailure, fmt.Sprintf(out.msg["preflightFailed"], name))
	}
	return exitOK
}
