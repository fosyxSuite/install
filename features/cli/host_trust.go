package cli

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/hostkeys"
	"fosyxinstaller/platform"
)

// trustIsTerminal bepaalt of stdin een terminal is; tests vervangen hem.
var trustIsTerminal = isTrustTerminal

// isTrustTerminal: een tekenapparaat dat niet /dev/null is.
func isTrustTerminal(r io.Reader) bool {
	f, ok := r.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	null, err := os.Stat(os.DevNull)
	return err != nil || !os.SameFile(info, null)
}

// runTrust voert 'host trust' uit. Volgorde: argumenten, dan (zonder netwerk) de
// eis van terminal of vlag (exit 2), dan de sleutel ophalen, vergelijken en bewaren.
func runTrust(cmd command, args []string, opts adapters.GlobalOptions, stdin io.Reader, out output) int {
	a, err := parseTrustArgs(args)
	if err != nil {
		return out.failure(exitUsage, out.msg["trustArgs"]+"\n"+commandHelp(cmd, out.msg))
	}
	if a.Fingerprint == "" && !trustIsTerminal(stdin) {
		return out.failure(exitUsage, out.msg["trustNeedsFlag"])
	}
	if a.Fingerprint != "" {
		if a.Fingerprint, err = hostkeys.NormalizeFingerprint(a.Fingerprint); err != nil {
			return out.failure(exitUsage, out.msg["trustBadFlag"])
		}
	}
	kind, err := adapters.ParseAdapterKind(firstNonEmpty(opts.Adapter, os.Getenv(adapters.EnvAdapter)))
	if err != nil {
		return out.adapterError(err)
	}
	sc, err := adapters.LoadScenarioRef(firstNonEmpty(opts.Scenario, os.Getenv(adapters.EnvScenario)))
	if err != nil {
		return out.adapterError(err)
	}
	shown, err := fetchShownKey(kind, sc, firstNonEmpty(a.Address, a.Name))
	if err != nil {
		return out.adapterError(err)
	}
	return runLogged(cmd, out, func(out output, dbPath string) int {
		return confirmAndSave(a, shown, stdin, opts.JSON, dbPath, out)
	})
}

// fetchShownKey haalt de getoonde vingerafdruk op (genormaliseerd) zonder te vertrouwen.
func fetchShownKey(kind string, sc adapters.Scenario, addr string) (string, error) {
	ssh := adapters.NewSSH(kind, sc)
	defer ssh.Close()
	fp, err := ssh.HostKeyFingerprint(context.Background(), addr)
	if err != nil {
		return "", err
	}
	return hostkeys.NormalizeFingerprint(fp)
}

// confirmAndSave vergelijkt met de bewaarde sleutel, vraagt zo nodig bevestiging en bewaart.
func confirmAndSave(a trustArgs, shown string, stdin io.Reader, asJSON bool, dbPath string, out output) int {
	db, err := platform.OpenDB("sqlite:" + dbPath)
	if err == nil {
		defer db.Close()
		err = platform.Migrate(db)
	}
	if err != nil {
		return out.failure(exitFailure, out.msg["trustStore"]+" "+err.Error())
	}
	repo := hostkeys.NewRepository(db, nil)
	ctx := context.Background()
	stored, has, err := repo.Get(ctx, a.Name)
	if err != nil {
		return out.failure(exitFailure, out.msg["trustStore"]+" "+err.Error())
	}
	decision := hostkeys.Decide(stored, has, shown)
	if decision == hostkeys.DecisionChanged {
		return out.failure(exitFailure, fmt.Sprintf(out.msg["trustChanged"], a.Name, stored, shown))
	}
	if a.Fingerprint != "" && a.Fingerprint != shown {
		return out.failure(exitFailure, fmt.Sprintf(out.msg["trustMismatch"], a.Name, a.Fingerprint, shown))
	}
	if decision == hostkeys.DecisionAsk && a.Fingerprint == "" {
		out.text(fmt.Sprintf(out.msg["trustShow"], a.Name, shown) + "\n" + out.msg["trustAsk"] + " ")
		line, _ := bufio.NewReader(stdin).ReadString('\n')
		if !hostkeys.ParseAnswer(line) {
			return out.failure(exitFailure, out.msg["trustDeclined"])
		}
	}
	if err := repo.Save(ctx, a.Name, shown); err != nil {
		return out.failure(exitFailure, out.msg["trustStore"]+" "+err.Error())
	}
	if asJSON {
		return out.json(map[string]any{"name": a.Name, "fingerprint": shown, "trusted": true})
	}
	return out.text(fmt.Sprintf(out.msg["trustSaved"], a.Name, shown) + "\n")
}
