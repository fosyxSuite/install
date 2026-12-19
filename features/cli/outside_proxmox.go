package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

// EnvAssumeProxmoxShell ("1" of "0") dwingt de uitkomst van de Proxmox-shelldetectie af (tests, automatisering).
const EnvAssumeProxmoxShell = "FOSYX_ASSUME_PROXMOX_SHELL"

// onProxmoxShell is vervangbaar in tests.
var onProxmoxShell = detectProxmoxShell

// detectProxmoxShell kijkt of deze machine een Proxmox-shell is (pveversion, /etc/pve, pvesh).
func detectProxmoxShell() bool {
	switch os.Getenv(EnvAssumeProxmoxShell) {
	case "1":
		return true
	case "0":
		return false
	}
	_, e1 := exec.LookPath("pveversion")
	_, e2 := exec.LookPath("pvesh")
	st, e3 := os.Stat("/etc/pve")
	return IsProxmoxShell(LocalProbe{HasPveversion: e1 == nil, HasPvesh: e2 == nil, HasEtcPve: e3 == nil && st.IsDir()})
}

// readRawLine leest één regel byte voor byte, zodat latere lezers van stdin niets missen.
func readRawLine(r io.Reader) (string, error) {
	var sb strings.Builder
	b := make([]byte, 1)
	for {
		n, err := r.Read(b)
		if n == 1 && b[0] == '\n' {
			return sb.String(), nil
		}
		if n == 1 {
			sb.WriteByte(b[0])
		}
		if err != nil {
			if sb.Len() > 0 {
				return sb.String(), nil
			}
			return "", err
		}
	}
}

// askOutsideProxmox stelt de vraag tot er yes of no is geantwoord. Op een terminal staat de vraag
// vóór het lezen; op gepijpte stdin nadat er een regel is gelezen, of bij einde van invoer als
// de vraag nog niet getoond is (zodat hij altijd de eerste regel is). Met --json gaan vraag en
// meldingen naar stderr. Einde van invoer geeft io.EOF.
func askOutsideProxmox(stdin io.Reader, asJSON bool, out output) (bool, error) {
	w := out.stdout
	if asJSON {
		w = out.stderr
	}
	term := wizardIsTerminal(stdin)
	asked := false
	for {
		if term {
			fmt.Fprint(w, OutsideProxmoxPrompt+" ")
			asked = true
		}
		line, err := readRawLine(stdin)
		if err != nil {
			if !asked {
				fmt.Fprintln(w, OutsideProxmoxPrompt)
			}
			return false, err
		}
		if !term {
			fmt.Fprintln(w, OutsideProxmoxPrompt)
			asked = true
		}
		if y, ok := OutsideAnswer(line); ok {
			return y, nil
		}
		fmt.Fprintln(w, OutsideAnswerHint)
	}
}

// runOutsideProxmoxGate draait vóór de wizard. proceed is waar als de wizard door mag
// (in een Proxmox-shell, of antwoord no); anders is code de exitcode. asked is waar als
// de vraag gesteld is (dan leest de wizard ook uit gepijpte stdin).
func runOutsideProxmoxGate(stdin io.Reader, asJSON bool, out output) (code int, proceed bool, asked bool) {
	if onProxmoxShell() {
		return exitOK, true, false
	}
	yes, err := askOutsideProxmox(stdin, asJSON, out)
	if err != nil {
		if errors.Is(err, io.EOF) {
			return out.failure(exitUsage, FormatOutsideInstructions()), false, true
		}
		return out.failure(exitFailure, out.redact.Redact(err.Error())), false, true
	}
	if !yes {
		return exitOK, true, true
	}
	if asJSON {
		return out.json(OutsideInstructionsDoc()), false, true
	}
	return out.text(FormatOutsideInstructions()), false, true
}
