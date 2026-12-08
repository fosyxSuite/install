package cli

import (
	"fmt"
	"io"
	"os"
	"strings"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/bundle"
)

// openAndVerify opent het bundelbestand en controleert het.
func openAndVerify(path string) (bundle.Report, error) {
	f, err := os.Open(path)
	if err != nil {
		return bundle.Report{}, err
	}
	defer f.Close()
	return bundle.VerifyBundle(f), nil
}

// runBundleVerify voert `app bundle verify BUNDEL.tar [--json]` uit: 0 bij kloppende sommen, 1 anders,
// 2 bij verkeerd gebruik.
func runBundleVerify(cmd command, args []string, opts adapters.GlobalOptions, out output) int {
	asJSON := opts.JSON
	var paths []string
	for _, a := range args {
		if a == "--json" {
			asJSON = true
		} else {
			paths = append(paths, a)
		}
	}
	if len(paths) != 1 || strings.HasPrefix(paths[0], "-") {
		return out.failure(exitUsage, out.msg["bundleUsage"])
	}
	rep, err := openAndVerify(paths[0])
	if err != nil {
		return out.failure(exitFailure, fmt.Sprintf(out.msg["bundleOpen"], paths[0]))
	}
	code := exitOK
	if asJSON {
		code = out.json(rep)
	} else {
		code = out.text(formatBundleReport(rep, out.msg))
	}
	if code != exitOK {
		return code
	}
	if !rep.OK {
		return out.failure(exitFailure, out.msg["bundleBad"])
	}
	return exitOK
}

// runOfflineInstall behandelt `app install --offline --bundle PAD ...`: eerst de bundel controleren
// (beschadigd: exitcode 1). Met --dry-run zonder --config volgt het offline-overzicht; met --config de
// gewone dry-run waarbij de internetcontrole wordt overgeslagen; zonder --dry-run de gewone installatie,
// waarbij het bundelpad via de interne vlag --offline-bundle doorgaat (de echte adapter gebruikt dan
// Core en database uit de bundel, zonder netwerk).
func runOfflineInstall(cmd command, tail []string, opts adapters.GlobalOptions, stdin io.Reader, secret string, out output) int {
	oa, rest, err := parseOfflineArgs(tail)
	if err != nil {
		return out.failure(exitUsage, out.msg["offlineNeedsBundle"])
	}
	rep, err := openAndVerify(oa.Bundle)
	if err != nil {
		return out.failure(exitFailure, fmt.Sprintf(out.msg["bundleOpen"], oa.Bundle))
	}
	if !rep.OK {
		return out.failure(exitFailure, fmt.Sprintf(out.msg["offlineRefused"], oa.Bundle)+"\n"+formatBundleReport(rep, out.msg))
	}
	if !dryRunRequested(rest) {
		return dispatchInstall(cmd, append(rest[:len(rest):len(rest)], "--offline-bundle", oa.Bundle), opts, stdin, secret, out)
	}
	if hasConfigFlag(rest) {
		return runInstallDryRunMode(cmd, rest, opts, stdin, secret, true, out)
	}
	if opts.JSON {
		return out.json(map[string]any{"offline": true, "internet_nodig": false, "bundel": oa.Bundle, "rapport": rep})
	}
	return out.text(formatOfflineDryRun(rep, oa.Bundle, out.msg))
}
