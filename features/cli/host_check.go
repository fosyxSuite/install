package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"fosyxinstaller/features/adapters"
)

// runHostCheck: zonder adapter-opties (--address, --token-id, --node, --cert-fingerprint) wordt de
// geregistreerde host `NAAM` gecontroleerd (checkRegisteredHost); met die opties blijft het oude gedrag.
func runHostCheck(cmd command, args []string, opts adapters.GlobalOptions, secret string, out output) int {
	flags := flag.NewFlagSet(cmd.name, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	address := flags.String("address", "", "")
	tokenID := flags.String("token-id", "", "")
	node := flags.String("node", "pve", "")
	certFP := flags.String("cert-fingerprint", "", "")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return out.text(commandHelp(cmd, out.msg))
		}
		return out.failure(exitUsage, fmt.Sprintf(out.msg["hostFlagError"], err))
	}

	kind, err := adapters.ParseAdapterKind(firstNonEmpty(opts.Adapter, os.Getenv(adapters.EnvAdapter)))
	if err != nil {
		return out.adapterError(err)
	}
	if flags.NArg() != 1 {
		return out.adapterError(fmt.Errorf("%w: 'host check' vraagt precies één hostnaam", adapters.ErrUsage))
	}
	name := flags.Arg(0)
	scenario := firstNonEmpty(opts.Scenario, os.Getenv(adapters.EnvScenario))
	legacy := false
	flags.Visit(func(*flag.Flag) { legacy = true })
	if !legacy {
		return checkRegisteredHost(cmd, kind, scenario, name, opts.JSON, out)
	}
	cfg := adapters.RealConfig{
		Address: firstNonEmpty(*address, name), Node: *node, TokenID: *tokenID,
		Secret: secret, CertFingerprint: *certFP,
	}
	return checkHost(kind, scenario, name, cfg, opts.JSON, out)
}

func checkHost(kind, scenario, name string, cfg adapters.RealConfig, asJSON bool, out output) int {
	sc, err := adapters.LoadScenarioRef(scenario)
	if err != nil {
		return out.adapterError(err)
	}
	set, err := adapters.NewSet(kind, sc, cfg)
	if err != nil {
		return out.adapterError(err)
	}
	report, err := adapters.RunHostCheck(context.Background(), set.Proxmox, name, kind)
	if report.Version != "" {
		if code := out.hostReport(report, asJSON); code != exitOK {
			return code
		}
	}
	if err != nil {
		return out.adapterError(err)
	}
	return exitOK
}

func firstNonEmpty(value, fallback string) string {
	if value != "" {
		return value
	}
	return fallback
}
