package cli

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/hostkeys"
	"fosyxinstaller/features/hosts"
	"fosyxinstaller/features/plan"
)

// planHostCheck controleert de keuzes tegen de host en geeft de (eventueel aangevulde) keuzes terug.
// Resultaat (keuzes, exitcode, ok): ok=false => de aanroeper stopt met die exitcode (er wordt niets opgeslagen).
//
//  1. Adapter kiezen: kind = adapters.ParseAdapterKind(firstNonEmpty(opts.Adapter, os.Getenv(adapters.EnvAdapter)));
//     scenario = adapters.LoadScenarioRef(firstNonEmpty(opts.Scenario, os.Getenv(adapters.EnvScenario)));
//     fouten via out.adapterError. Neem het patroon over uit checkRegisteredHost (host_check_registered.go).
//  2. Met kind == adapters.AdapterFake: adapters.NewSet(kind, sc, adapters.RealConfig{}) zonder geregistreerde host.
//     Anders: loadRegisteredHost(ctx, dbPath, k.Host) (fout => out.failure(exitFailure, hostFailure(err, k.Host, out.msg))),
//     out.redact.Add(secretValueTexts(secret)...), SSH-host => out.failure(exitFailure, fmt.Sprintf(out.msg["hostCheckSSH"], k.Host)),
//     en adapters.NewSet(kind, sc, realConfigFor(host, secret)).
//  3. set.Proxmox.Storages(ctx) en .Bridges(ctx) opvragen; een fout => out.adapterError(err).
//  4. Is k.Opslag of k.Bridge leeg EN isTerminal(stdin): stel plan.SuggestStorage / plan.SuggestBridge voor
//     met fmt.Sprintf(out.msg["planAskStorage"], naam) of out.msg["planAskBridge"] op stdout, lees één regel van stdin
//     (bufio) en gebruik hostkeys.ParseAnswer(regel). Ja => vul k.Opslag/k.Bridge in. Nee => out.failure(exitFailure,
//     out.msg["planDeclined"]). Geen voorstel mogelijk: laat leeg, stap 5 meldt het.
//     Niet interactief: niets invullen.
//  5. err := plan.CheckHostChoices(k, storages, bridges); err != nil => out.failure(adapters.ExitCode(err), out.redact.Redact(err.Error())).
//  6. Anders (k, exitOK, true).
func planHostCheck(k plan.Keuzes, opts adapters.GlobalOptions, stdin io.Reader, dbPath string, out output) (plan.Keuzes, int, bool) {
	ctx := context.Background()

	kind, err := adapters.ParseAdapterKind(firstNonEmpty(opts.Adapter, os.Getenv(adapters.EnvAdapter)))
	if err != nil {
		return k, out.adapterError(err), false
	}
	sc, err := adapters.LoadScenarioRef(firstNonEmpty(opts.Scenario, os.Getenv(adapters.EnvScenario)))
	if err != nil {
		return k, out.adapterError(err), false
	}

	var rc adapters.RealConfig
	if kind != adapters.AdapterFake {
		host, secret, err := loadRegisteredHost(ctx, dbPath, k.Host)
		if err != nil {
			return k, out.failure(exitFailure, hostFailure(err, k.Host, out.msg)), false
		}
		out.redact.Add(secretValueTexts(secret)...)
		if host.AuthType != hosts.AuthToken {
			return k, out.failure(exitFailure, fmt.Sprintf(out.msg["hostCheckSSH"], k.Host)), false
		}
		rc = realConfigFor(host, secret)
	}

	set, err := adapters.NewSet(kind, sc, rc)
	if err != nil {
		return k, out.adapterError(err), false
	}

	storages, err := set.Proxmox.Storages(ctx)
	if err != nil {
		return k, out.adapterError(err), false
	}
	bridges, err := set.Proxmox.Bridges(ctx)
	if err != nil {
		return k, out.adapterError(err), false
	}

	if (k.Opslag == "" || k.Bridge == "") && isTerminal(stdin) {
		reader := bufio.NewReader(stdin)

		if k.Opslag == "" {
			if name, ok := plan.SuggestStorage(storages); ok {
				fmt.Fprintf(out.stdout, out.msg["planAskStorage"], name)
				line, _ := reader.ReadString('\n')
				if !hostkeys.ParseAnswer(line) {
					return k, out.failure(exitFailure, out.msg["planDeclined"]), false
				}
				k.Opslag = name
			}
		}

		if k.Bridge == "" {
			if name, ok := plan.SuggestBridge(bridges); ok {
				fmt.Fprintf(out.stdout, out.msg["planAskBridge"], name)
				line, _ := reader.ReadString('\n')
				if !hostkeys.ParseAnswer(line) {
					return k, out.failure(exitFailure, out.msg["planDeclined"]), false
				}
				k.Bridge = name
			}
		}
	}

	if err := plan.CheckHostChoices(k, storages, bridges); err != nil {
		return k, out.failure(adapters.ExitCode(err), out.redact.Redact(err.Error())), false
	}

	return k, exitOK, true
}
