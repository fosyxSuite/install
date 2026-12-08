package cli

import (
	"context"
	"fmt"
	"os"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/hosts"
)

// runSystem voert `app system NAAM [--json]` uit: roept SystemInfo aan op de gekozen adapter.
// Een mislukte meting is een resultaat (exit 0); een fout van SystemInfo zelf (bv. 'niet
// geïmplementeerd' op de echte adapter) geeft exit 1 op stderr.
func runSystem(cmd command, args []string, opts adapters.GlobalOptions, out output) int {
	a, err := parseSystemArgs(args)
	if err != nil {
		return out.failure(exitUsage, fmt.Sprintf(out.msg["systemArgs"], err)+"\n"+out.msg["usage.system"])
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
		sc = applyFakeDNSFail(sc, os.Getenv)
	}
	asJSON := opts.JSON || a.JSON
	return runLogged(cmd, out, func(out output, dbPath string) int {
		ctx := context.Background()
		host, secret, err := loadRegisteredHost(ctx, dbPath, a.Host)
		if err != nil {
			return out.failure(exitFailure, hostFailure(err, a.Host, out.msg))
		}
		out.redact.Add(secretValueTexts(secret)...)
		if kind != adapters.AdapterFake && host.AuthType != hosts.AuthToken {
			return out.failure(exitFailure, fmt.Sprintf(out.msg["hostCheckSSH"], a.Host))
		}
		set, err := adapters.NewSet(kind, sc, realConfigFor(host, secret))
		if err != nil {
			return out.adapterError(err)
		}
		info, err := set.Proxmox.SystemInfo(ctx)
		if err != nil {
			return out.failure(exitFailure, err.Error())
		}
		rep := systemReportFor(info, out.redact.Redact)
		if asJSON {
			return out.json(rep)
		}
		return out.text(formatSystemReport(rep, out.msg))
	})
}
