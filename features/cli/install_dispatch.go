package cli

import (
	"io"
	"os"
	"slices"
	"strings"

	"fosyxinstaller/features/adapters"
)

// requiredInstallFlags zijn de vlaggen die `app install` zonder configuratie nodig heeft.
var requiredInstallFlags = []string{"--config", "--address", "--token-id", "FOSYX_PVE_TOKEN"}

// flagName geeft de naam van een vlag zonder streepjes en zonder =waarde ("" als a geen vlag is).
func flagName(a string) string {
	if !strings.HasPrefix(a, "-") {
		return ""
	}
	name := strings.TrimLeft(a, "-")
	if i := strings.Index(name, "="); i >= 0 {
		name = name[:i]
	}
	return name
}

// installHasInput is waar als args --config, --resume, --restart of -h/--help bevatten,
// of als FOSYX_INSTALL_RESUME=1 gezet is.
func installHasInput(args []string) bool {
	if os.Getenv("FOSYX_INSTALL_RESUME") == "1" {
		return true
	}
	for _, a := range args {
		switch flagName(a) {
		case "config", "resume", "restart", "h", "help":
			return true
		}
	}
	return false
}

// withoutResume haalt de vlag --resume uit args (hij vervolgt gewoon met de bewaarde configuratie).
func withoutResume(args []string) []string {
	res := make([]string, 0, len(args))
	for _, a := range args {
		if a == "--resume" || a == "-resume" {
			continue
		}
		res = append(res, a)
	}
	return res
}

// offlineRequested is waar als args --offline of --bundle bevat.
func offlineRequested(args []string) bool {
	return slices.ContainsFunc(args, func(a string) bool {
		n := flagName(a)
		return n == "offline" || n == "bundle"
	})
}

// missingInstallInput meldt verkeerd gebruik (exitcode 2) vóór er iets geopend wordt.
// Met --json is stdout precies één document en blijft stderr leeg.
func missingInstallInput(asJSON bool, out output) int {
	text := "app install needs input: give --config <file> (add --yes or --non-interactive for automation), " +
		"or --address, --token-id and the environment variable FOSYX_PVE_TOKEN, or continue with --resume or --restart."
	if asJSON {
		out.json(map[string]any{
			"status": "usage_error",
			"fout": map[string]any{
				"code":          "missing_required_flags",
				"oorzaak":       text,
				"volgende_stap": "Run: app install --config install.json --yes --json",
			},
			"ontbrekende_vlaggen": requiredInstallFlags,
		})
		return exitUsage
	}
	return out.failure(exitUsage, text+"\nMissing: "+strings.Join(requiredInstallFlags, ", "))
}

// checkInstallUsage controleert vlaggen en adapternaam VÓÓR er een config, database of
// adapter aangeraakt wordt. Een onbekende vlag of ongeldige waarde geeft exitcode 2 met
// de gebruiksmelding op stderr (stdout blijft leeg). ok is false als de run daar eindigt.
func checkInstallUsage(cmd command, tail []string, opts adapters.GlobalOptions, out output) (int, bool) {
	if _, code, ok := parseInstallArgs(cmd, withoutResume(tail), out); !ok {
		return code, false
	}
	if name := firstNonEmpty(opts.Adapter, os.Getenv(adapters.EnvAdapter)); name != "" {
		if _, err := adapters.ParseAdapterKind(name); err != nil {
			return out.adapterError(err), false
		}
	}
	return exitOK, true
}

// dispatchInstall kiest tussen wizard, offline, dry-run, de melding "nog niet beschikbaar" en de echte installatie.
// Zonder invoer op een terminal start de wizard (zonder terminal: exitcode 2 met de vlaggenlijst).
// --show-admin-password wordt hier uit de argumenten gehaald; na een geslaagde installatie
// (nooit bij --json) volgt de regel over het beheerderswachtwoord op stdout.
func dispatchInstall(cmd command, tail []string, opts adapters.GlobalOptions, stdin io.Reader, secret string, out output) int {
	if offlineRequested(tail) {
		return runOfflineInstall(cmd, tail, opts, stdin, secret, out)
	}
	tail, show := extractShowAdminPassword(tail)
	if len(tail) == 0 && !opts.JSON && !installHasInput(tail) && wizardIsTerminal(stdin) {
		return runWizard(command{name: "wizard"}, nil, opts, stdin, secret, out)
	}
	if dryRunRequested(tail) {
		return runInstallDryRun(cmd, tail, opts, stdin, secret, out)
	}
	if code, ok := checkInstallUsage(cmd, tail, opts, out); !ok {
		return code
	}
	if !installHasInput(tail) {
		return missingInstallInput(opts.JSON, out)
	}
	tail = withoutResume(tail)
	if realInstallUnavailable(tail) {
		return out.failure(exitUsage, out.msg["installUnavailable"])
	}
	args, cleanup, _ := strictConfigArgs(tail)
	defer cleanup()
	note := &adminPasswordNote{Show: show}
	out.adminNote = note
	code := runInstall(cmd, args, opts, stdin, secret, out)
	if code != exitOK || opts.JSON {
		return code
	}
	return out.text(formatAdminPasswordNote(*note))
}
