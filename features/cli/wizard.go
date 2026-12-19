package cli

import (
	"bufio"
	"context"
	"errors"
	"io"

	"fosyxinstaller/features/adapters"
)

// wizardIsTerminal is vervangbaar in tests.
var wizardIsTerminal = isTerminal

// runWizard leidt de gebruiker door stappen 1 t/m 3 (host, voorbereiding, installeren).
// Buiten een Proxmox-shell komt eerst de vraag 'Installeren op een bestaande Proxmox-host? (yes/no)'
// (zie runOutsideProxmoxGate); is die gesteld en met no beantwoord, dan leest de wizard ook uit
// gepijpte stdin. In een Proxmox-shell zonder terminal: exitcode 2 met verwijzing naar de
// niet-interactieve modus en naar FOSYX_PVE_TOKEN. Een zelf gemaakt tijdelijk token wordt op elk einde verwijderd.
func runWizard(cmd command, args []string, opts adapters.GlobalOptions, stdin io.Reader, secret string, out output) int {
	if len(args) != 0 {
		return out.usageError(out.msg["unexpected"], out.redact.Redact(args[0]), cmd.name)
	}
	code, proceed, asked := runOutsideProxmoxGate(stdin, opts.JSON, out)
	if !proceed {
		return code
	}
	if opts.JSON {
		return out.failure(exitUsage, out.msg["wizardJSON"])
	}
	if !asked && !wizardIsTerminal(stdin) {
		return out.failure(exitUsage, out.msg["wizardNoTerminal"]+wizardNeedTokenHint)
	}
	w := wizardIO{in: bufio.NewReader(stdin), out: out, raw: stdin, temp: &wizardTemp{}}
	defer guardWizardInterrupt(w)()
	defer releaseWizardToken(context.Background(), w)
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
