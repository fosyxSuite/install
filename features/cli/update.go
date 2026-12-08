package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"strings"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/update"
)

// updateArgs zijn de vlaggen van `app update`.
type updateArgs struct {
	DryRun bool
	Yes    bool
}

// parseUpdateArgs leest --dry-run, --yes met een flag.FlagSet (uitvoer naar
// io.Discard). Fout bij onbekende vlag of losse argumenten (aanroeper: exit 2).
// --json en --adapter zijn al door SplitGlobalArgs verwerkt.
func parseUpdateArgs(args []string) (updateArgs, error) {
	fs := flag.NewFlagSet("update", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var a updateArgs
	fs.BoolVar(&a.DryRun, "dry-run", false, "toon het plan zonder te wijzigen")
	fs.BoolVar(&a.Yes, "yes", false, "werk bij zonder te vragen")
	if err := fs.Parse(args); err != nil {
		return updateArgs{}, err
	}
	if fs.NArg() > 0 {
		return updateArgs{}, fmt.Errorf("onverwacht argument: %s", fs.Arg(0))
	}
	return a, nil
}

// runUpdate voert `app update` uit en geeft de exitcode:
//  1. parseUpdateArgs; fout → out.usageError met msg["updateArgs"] (exit 2).
//  2. Zonder DryRun en zonder Yes → exit 2 met msg["updateArgs"] (nooit interactief vragen).
//  3. opts.Adapter moet fake zijn (zie install_core.go: r.kind != adapters.AdapterFake gebruikt
//     adapters.AdapterFake); anders out.failure(exitFailure, msg["updateRealUnsupported"]).
//  4. updater := adapters.NewFakeCoreUpdater(opts.Scenario).
//  5. DryRun: update.ReadPlan → formatUpdatePlan (of out.json(plan) bij opts.JSON), exit 0.
//     Fout van ReadPlan: out.failure(exitFailure, fout).
//  6. Anders update.Apply → writeUpdateResult.
func runUpdate(cmd command, args []string, opts adapters.GlobalOptions, stdin io.Reader, out output) int {
	a, err := parseUpdateArgs(args)
	if err != nil {
		return out.usageError("%s", out.msg["updateArgs"])
	}
	if !a.DryRun && !a.Yes {
		return out.usageError("%s", out.msg["updateArgs"])
	}
	if opts.Adapter != adapters.AdapterFake {
		return out.failure(exitFailure, out.msg["updateRealUnsupported"])
	}

	ctx := context.Background()
	updater := adapters.NewFakeCoreUpdater(opts.Scenario)

	if a.DryRun {
		plan, err := update.ReadPlan(ctx, updater)
		if err != nil {
			return out.failure(exitFailure, err.Error())
		}
		if opts.JSON {
			return out.json(plan)
		}
		return out.text(out.redact.Redact(formatUpdatePlan(plan, out.msg)) + "\n")
	}

	res := update.Apply(ctx, updater)
	return writeUpdateResult(res, opts.JSON, out)
}

// formatUpdatePlan maakt de tekst van een dry-run met msg-sleutels: eerst updatePlanHead,
// dan updateCurrent en updateLatest, dan per stap een genummerde regel "  1. <updateStep.<stap>>".
// Is p.UpToDate: alleen de regel updateUpToDate (met de huidige versie).
func formatUpdatePlan(p update.Plan, msg messages) string {
	if p.UpToDate {
		return fmt.Sprintf(msg["updateUpToDate"], p.Current)
	}
	lines := []string{
		msg["updatePlanHead"],
		fmt.Sprintf(msg["updateCurrent"], p.Current),
		fmt.Sprintf(msg["updateLatest"], p.Latest),
	}
	for i, step := range p.Steps {
		lines = append(lines, fmt.Sprintf("  %d. %s", i+1, msg["updateStep."+step]))
	}
	return strings.Join(lines, "\n")
}

// writeUpdateResult toont de uitkomst en geeft update.ExitCodeFor(res).
// JSON: één document op stdout (res), stderr leeg. Tekst:
//   - updated: stdout updateDone(from, to); up_to_date: updateUpToDate(from)
//   - rolled_back: stdout updateRolledBack(from); stderr (exit 1) updateCause(res.Error)
//   - rollback_failed: stdout updateRollbackFailed; stderr updateCause(res.Error) en daarna
//     updateRollbackWarning(res.RollbackError) als aparte regel
//   - failed: stderr updateFailed(res.Error)
//
// Alles via out.redact (out.failure doet dat al); gebruik context.Background niet nodig.
func writeUpdateResult(res update.Result, asJSON bool, out output) int {
	code := update.ExitCodeFor(res)
	if asJSON {
		if c := out.json(redactUpdateResult(res, out.redact.Redact)); c != exitOK {
			return c
		}
		return code
	}
	switch res.Status {
	case "updated":
		if c := out.text(out.redact.Redact(fmt.Sprintf(out.msg["updateDone"], res.From, res.To)) + "\n"); c != exitOK {
			return c
		}
	case "up_to_date":
		if c := out.text(out.redact.Redact(fmt.Sprintf(out.msg["updateUpToDate"], res.From)) + "\n"); c != exitOK {
			return c
		}
	case "rolled_back":
		if c := out.text(out.redact.Redact(fmt.Sprintf(out.msg["updateRolledBack"], res.From)) + "\n"); c != exitOK {
			return c
		}
		out.failure(code, fmt.Sprintf(out.msg["updateCause"], res.Error))
	case "rollback_failed":
		if c := out.text(out.redact.Redact(out.msg["updateRollbackFailed"]) + "\n"); c != exitOK {
			return c
		}
		out.failure(code, fmt.Sprintf(out.msg["updateCause"], res.Error))
		out.failure(code, fmt.Sprintf(out.msg["updateRollbackWarning"], res.RollbackError))
	case "failed":
		out.failure(code, fmt.Sprintf(out.msg["updateFailed"], res.Error))
	}
	return code
}

// redactUpdateResult maskeert alle tekstvelden van een update-uitkomst vóór JSON-serialisatie.
func redactUpdateResult(res update.Result, redact func(string) string) update.Result {
	res.From = redact(res.From)
	res.To = redact(res.To)
	res.Status = redact(res.Status)
	res.Error = redact(res.Error)
	res.RollbackError = redact(res.RollbackError)
	return res
}

var _ = context.Background
var _ = flag.ContinueOnError
