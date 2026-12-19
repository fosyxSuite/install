package cli

import (
	"fmt"
	"io"
	"maps"
	"os"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/platform"
)

const (
	exitOK      = 0
	exitFailure = 1
	exitUsage   = 2
)

// Run voert één commando uit en geeft de exitcode terug. args bevat alleen
// de argumenten na de programmanaam. version is de versie van deze build.
func Run(args []string, stdout, stderr io.Writer, version string) int {
	return run(args, os.Stdin, stdout, stderr, version)
}

// RunWithInput is Run met een eigen stdin (voor tests en pijpen).
func RunWithInput(args []string, stdin io.Reader, stdout, stderr io.Writer, version string) int {
	return run(args, stdin, stdout, stderr, version)
}

// fullCommandTable is de volledige commandotabel.
func fullCommandTable() []command {
	table := append(withHostCheckExamples(commands()), wizardCommands()...)
	table = append(table, licensesCommands()...)
	table = append(table, licenseCommands()...)
	table = append(table, proxmoxCommands()...)
	table = append(table, updateCommands()...)
	return append(table, bundleCommands()...)
}

func globalDefaults() adapters.GlobalOptions { return adapters.GlobalOptions{} }

func envTokenName() string { return adapters.EnvToken }

func run(args []string, stdin io.Reader, stdout, stderr io.Writer, version string) int {
	lang := pickLanguage(os.Getenv("APP_LANG"))
	msg := translations(lang)
	maps.Copy(msg, wizardMessages(lang))
	maps.Copy(msg, licensesMessages(lang))
	maps.Copy(msg, licenseMessages(lang))
	maps.Copy(msg, proxmoxMessages(lang))
	maps.Copy(msg, updateMessages(lang))
	maps.Copy(msg, bundleMessages(lang))
	secret := os.Getenv(adapters.EnvToken)
	out := output{stdout: stdout, stderr: stderr, msg: msg, redact: platform.NewRedactor(secret)}
	if code, handled := routeAutomation(args, stdin, out); handled {
		return code
	}
	opts, rest, err := adapters.SplitGlobalArgs(args)
	if err != nil {
		return out.adapterError(err)
	}

	table := fullCommandTable()
	if len(rest) == 0 {
		return runWizard(command{name: "wizard"}, nil, opts, stdin, secret, out)
	}
	cmd, tail, found := findCommand(table, rest)
	if !found {
		return out.usageError(msg["unknown"], out.redact.Redact(rest[0]))
	}
	if len(tail) == 1 && isHelp(tail[0]) {
		return out.text(commandHelp(cmd, msg))
	}
	if cmd.name == "install" || cmd.name == "wizard" {
		if f, ok := removedFlag(tail); ok {
			return out.failure(exitUsage, "onbekende optie: "+f)
		}
	}
	switch cmd.name {
	case "wizard":
		return runWizard(cmd, tail, opts, stdin, secret, out)
	case "host check":
		return runHostCheck(cmd, tail, opts, secret, out)
	case "host trust":
		return runTrust(cmd, tail, opts, stdin, out)
	case "install":
		return dispatchInstall(cmd, tail, opts, stdin, secret, out)
	case "update":
		return runUpdate(cmd, tail, opts, stdin, out)
	case "bundle":
		return out.failure(exitUsage, commandHelp(cmd, msg))
	case "bundle create":
		return runBundleCreate(tail, opts, out)
	case "bundle verify":
		return runBundleVerify(cmd, tail, opts, out)
	case "proxmox install":
		if headless, resume := headlessFlags(tail); headless || resume {
			return headlessRun(out)
		}
		return runProxmoxInstall(cmd, tail, opts, out)
	case "config validate", "config show":
		return runConfig(cmd, tail, stdin, opts.JSON, out)
	case "plan", "plan show":
		return runPlan(cmd, tail, opts, stdin, out)
	case "preflight":
		return runPreflight(cmd, tail, opts, out)
	case "system":
		return runSystem(cmd, tail, opts, out)
	case "secret set", "secret list":
		return runSecret(cmd, tail, stdin, opts.JSON, out)
	case "host add", "host list", "host remove":
		return runHost(cmd, tail, stdin, opts.JSON, out)
	case "license set", "license show":
		return runLicense(cmd, tail, stdin, opts.JSON, out)
	}
	if cmd.name == "logs" && len(tail) != 0 {
		if len(tail) == 1 && tail[0] == "--json" {
			return runLogs(true, out)
		}
		return out.failure(exitUsage, fmt.Sprintf(msg["unexpected"], out.redact.Redact(tail[0]), cmd.name)+
			"\nGebruik: "+msg["usage.logs"])
	}
	if len(tail) != 0 {
		return out.usageError(msg["unexpected"], out.redact.Redact(tail[0]), cmd.name)
	}

	switch cmd.name {
	case "help":
		return out.text(helpText(table, msg))
	case "version":
		if opts.JSON {
			return out.json(struct {
				Version string `json:"version"`
			}{Version: version})
		}
		return out.text(fmt.Sprintf("app version %s\n", version))
	case "licenses":
		return runLicenses(opts.JSON, msg, out)
	case "status":
		return runStatus(opts.JSON, out)
	case "logs":
		return runLogs(opts.JSON, out)
	}
	return out.usageError(msg["unknown"], cmd.name)
}
