package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/hosts"
	"fosyxinstaller/features/installer"
)

// newAdapterSet maakt de adapters voor de dry-run; een test kan dit vervangen door een telende nepadapter.
var newAdapterSet = adapters.NewSet

// safeConfigError verwijdert details uit een JSON-fout: die kunnen tekens uit een configuratiewaarde bevatten.
func safeConfigError(err error) string {
	msg := err.Error()
	if strings.HasPrefix(msg, "geen geldige JSON") {
		return "geen geldige JSON"
	}
	return msg
}

// dryRunRequested is waar als args --dry-run bevatten.
func dryRunRequested(args []string) bool {
	return slices.Contains(args, "--dry-run") || slices.Contains(args, "--dry-run=true")
}

// dryRunAddress geeft het Proxmox-adres voor de preflight: joinAddress(address, port) als
// address gegeven is, anders host (cfg.Host).
func dryRunAddress(address, port, host string) string {
	if address != "" {
		return joinAddress(address, port)
	}
	return host
}

// runInstallDryRun voert `app install --dry-run --config PAD` uit: preflight en stappenoverzicht,
// zonder iets te wijzigen. Exitcode 0; 1 bij een preflight-fout (overzicht wordt toch getoond);
// 2 bij een ontbrekend of ongeldig configuratiebestand of verkeerd gebruik.
func runInstallDryRun(cmd command, args []string, opts adapters.GlobalOptions, stdin io.Reader, secret string, out output) int {
	return runInstallDryRunMode(cmd, args, opts, stdin, secret, false, out)
}

// runInstallDryRunMode is runInstallDryRun; met offline=true wordt de internetcontrole van de
// preflight overgeslagen (hosts.SkipInternet).
func runInstallDryRunMode(cmd command, args []string, opts adapters.GlobalOptions, stdin io.Reader, secret string, offline bool, out output) int {
	flags, path, values := configFlags(cmd.name)
	flags.Bool("dry-run", false, "")
	flags.Bool("yes", false, "")
	flags.Bool("restart", false, "")
	gateway := flags.String("gateway", "", "")
	tokenID := flags.String("token-id", "", "")
	node := flags.String("node", "pve", "")
	certFP := flags.String("cert-fingerprint", "", "")
	rf := addRealFlags(flags)
	if err := flags.Parse(args); err != nil || flags.NArg() != 0 || *path == "" {
		return out.failure(exitUsage, out.msg["dryRunNeedsConfig"])
	}
	data, err := readConfigSource(*path, stdin)
	if err != nil {
		return out.failure(exitUsage, fmt.Sprintf(out.msg["dryRunConfigRead"], *path))
	}
	file, err := decodeDryRunConfig(data)
	if err != nil {
		return out.failure(exitUsage, fmt.Sprintf(out.msg["dryRunConfigInvalid"], safeConfigError(err)))
	}
	explicit := map[string]bool{}
	flags.Visit(func(f *flag.Flag) { explicit[f.Name] = true })
	fromFlags := dryRunConfig{
		Host: values.Host, Storage: values.Storage, Bridge: values.Bridge, DHCP: values.DHCP, IP: values.IP,
		Gateway: *gateway, Name: values.Name, Domain: values.Domain, AdminUser: values.Admin.Username,
	}
	cfg := mergeDryRunConfig(file, fromFlags, explicit)
	if cfg.Host == "" {
		return out.failure(exitUsage, out.msg["dryRunMissingHost"])
	}
	rc := adapters.RealConfig{
		Address: dryRunAddress(*rf.address, *rf.port, cfg.Host),
		Node:    *node, TokenID: *tokenID, Secret: secret, CertFingerprint: *certFP,
	}
	checks, code, ok := dryRunPreflight(opts, rc, offline, out)
	if !ok {
		return code
	}
	rep := dryRunReportFor(checks, installer.BuildDryRun(dryRunKeuzes(cfg)), out.redact.Redact)
	if opts.JSON {
		code = out.json(rep)
	} else {
		code = out.text(formatDryRun(rep, out.msg))
	}
	if code != exitOK {
		return code
	}
	if hosts.HasError(checks) {
		return out.failure(exitFailure, out.msg["dryRunPreflightFailed"])
	}
	return exitOK
}

// dryRunPreflight kiest de adapter (fake of real) en voert de preflight uit.
// Bij offline=true is de internetcontrole overgeslagen (ok, "overgeslagen").
func dryRunPreflight(opts adapters.GlobalOptions, rc adapters.RealConfig, offline bool, out output) ([]hosts.PreflightCheck, int, bool) {
	kind, err := adapters.ParseAdapterKind(firstNonEmpty(opts.Adapter, os.Getenv(adapters.EnvAdapter)))
	if err != nil {
		return nil, out.adapterError(err), false
	}
	sc, err := adapters.LoadScenarioRef(firstNonEmpty(opts.Scenario, os.Getenv(adapters.EnvScenario)))
	if err != nil {
		return nil, out.adapterError(err), false
	}
	if kind == adapters.AdapterFake {
		if sc, err = applyFakeSystem(sc, os.Getenv); err != nil {
			return nil, out.failure(exitUsage, err.Error()), false
		}
	}
	set, err := newAdapterSet(kind, sc, rc)
	if err != nil {
		return nil, out.adapterError(err), false
	}
	checks := hosts.Preflight(context.Background(), set.Proxmox)
	if offline {
		checks = hosts.SkipInternet(checks)
	}
	return checks, exitOK, true
}
