package cli

import (
	"bufio"
	"context"
	"errors"
	"io"

	"fosyxinstaller/features/adapters"
)

// wizardIsTerminal is vervangbaar in tests.
var wizardIsTerminal = isTrustTerminal

// runWizard leidt de gebruiker op een terminal door stappen 1 t/m 3 (host, voorbereiding, installeren).
// Zonder terminal (stdin is een pijp of /dev/null): exitcode 2 met verwijzing naar de niet-interactieve modus.
func runWizard(cmd command, args []string, opts adapters.GlobalOptions, stdin io.Reader, secret string, out output) int {
	if len(args) != 0 {
		return out.usageError(out.msg["unexpected"], out.redact.Redact(args[0]), cmd.name)
	}
	if opts.JSON {
		return out.failure(exitUsage, out.msg["wizardJSON"])
	}
	if !wizardIsTerminal(stdin) {
		return out.failure(exitUsage, out.msg["wizardNoTerminal"])
	}
	w := wizardIO{in: bufio.NewReader(stdin), out: out, raw: stdin}
	out.text(out.msg["wizardIntro"] + "\n")
	answers, err := gatherWizardAnswers(context.Background(), w, opts)
	if err != nil {
		if errors.Is(err, io.EOF) {
			return out.failure(exitUsage, out.msg["wizardAborted"])
		}
		return out.failure(exitFailure, out.redact.Redact(err.Error()))
	}
	return finishWizard(cmd, w, answers, opts, secret)
}
