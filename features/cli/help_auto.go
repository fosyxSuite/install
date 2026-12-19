package cli

import (
	"errors"
	"fmt"
	"io"
	"strings"
)

// autoArgs zijn de parameters van de automatisering zonder subcommando.
type autoArgs struct {
	Yes           bool
	Mode          string
	SSH           string
	PasswordFile  string
	PasswordStdin bool
	JSON          bool
}

const autoModes = "local|instructions|debian|ssh"

const autoHelp = `FosyxInstaller - automatiseren zonder vragen

Gebruik:
  ./fosyx-installer --yes --mode local|instructions|debian|ssh [opties]

Parameters:
  --yes                       geen vragen stellen (verplicht voor automatisering)
  --mode MODUS                local, instructions, debian of ssh
  --ssh user@host[:poort]     doelhost (alleen bij --mode ssh)
  --ssh-password-file PAD     bestand met het SSH-wachtwoord (bij --mode ssh)
  --ssh-password-stdin        lees het SSH-wachtwoord van stdin (bij --mode ssh)
  --json                      machineleesbare uitvoer (JSON)
  --help, -h                  toon deze hulp

Een wachtwoord geef je nooit als gewone vlagwaarde; dat wordt geweigerd.
Gebruik --ssh-password-file of --ssh-password-stdin. Alleen IPv4-adressen.
Wachtwoorden, tokens en sleutels komen nooit in uitvoer of op de opdrachtregel.

Voorbeelden:

Op een Proxmox-host
  ./fosyx-installer --yes --mode local

Op een kale Debian 13
  ./fosyx-installer --yes --mode debian

Op afstand via SSH, met wachtwoordbestand
  ./fosyx-installer --yes --mode ssh --ssh root@192.0.2.10:22 --ssh-password-file /pad/naar/bestand

Op afstand via SSH, met wachtwoord via stdin
  cat /pad/naar/bestand | ./fosyx-installer --yes --mode ssh --ssh root@192.0.2.10 --ssh-password-stdin

Installeren met een configuratiebestand
  ./fosyx-installer install --config install.json --yes

Installeren met JSON-uitvoer
  ./fosyx-installer install --config install.json --yes --json

Status bekijken
  ./fosyx-installer status

Exitcodes:
  0  gelukt
  1  mislukt
  2  ontbrekende of ongeldige parameter
`

func autoHelpText() string { return autoHelp }

var errPasswordFlag = errors.New("een wachtwoord als vlagwaarde is niet toegestaan: gebruik --ssh-password-file PAD of --ssh-password-stdin")

// splitFlag splitst "--naam=waarde" in naam en waarde.
func splitFlag(arg string) (name, value string, hasValue bool) {
	if i := strings.Index(arg, "="); i > 0 && strings.HasPrefix(arg, "--") {
		return arg[:i], arg[i+1:], true
	}
	return arg, "", false
}

func isAutoFlag(arg string) bool {
	name, _, _ := splitFlag(arg)
	switch name {
	case "--yes", "--mode", "--ssh", "--ssh-password", "--ssh-password-file", "--ssh-password-stdin":
		return true
	}
	return false
}

// parseAutoArgs leest de automatiseringsparameters en controleert ze.
func parseAutoArgs(args []string) (autoArgs, error) {
	var a autoArgs
	for i := 0; i < len(args); i++ {
		name, value, has := splitFlag(args[i])
		switch name {
		case "--yes":
			a.Yes = true
		case "--json":
			a.JSON = true
		case "--ssh-password-stdin":
			a.PasswordStdin = true
		case "--ssh-password":
			return a, errPasswordFlag
		case "--mode", "--ssh", "--ssh-password-file":
			if !has {
				if i+1 >= len(args) {
					return a, fmt.Errorf("de parameter %s mist een waarde", name)
				}
				i++
				value = args[i]
			}
			a.set(name, value)
		default:
			return a, fmt.Errorf("onbekende parameter %s", args[i])
		}
	}
	return a, a.validate()
}

func (a *autoArgs) set(name, value string) {
	switch name {
	case "--mode":
		a.Mode = value
	case "--ssh":
		a.SSH = value
	case "--ssh-password-file":
		a.PasswordFile = value
	}
}

// validate controleert modus en de SSH-parameters.
func (a autoArgs) validate() error {
	switch a.Mode {
	case "":
		return fmt.Errorf("de parameter --mode ontbreekt (%s)", autoModes)
	case "local", "instructions", "debian":
		return nil
	case "ssh":
	default:
		return fmt.Errorf("ongeldige waarde voor --mode: gebruik %s", autoModes)
	}
	if a.SSH == "" {
		return errors.New("de parameter --ssh ontbreekt (user@host[:poort])")
	}
	if a.PasswordFile != "" && a.PasswordStdin {
		return errors.New("gebruik --ssh-password-file óf --ssh-password-stdin, niet beide")
	}
	if a.PasswordFile == "" && !a.PasswordStdin {
		return errors.New("de parameter --ssh-password-file of --ssh-password-stdin ontbreekt")
	}
	return nil
}

func hasHelp(args []string) bool {
	for _, a := range args {
		if isHelp(a) {
			return true
		}
	}
	return false
}

// routeAutomation behandelt aanroepen die met een automatiseringsparameter of
// --help/-h beginnen. handled=false laat de gewone commandoverwerking doorgaan.
func routeAutomation(args []string, _ io.Reader, out output) (int, bool) {
	if len(args) == 0 || !(isHelp(args[0]) || isAutoFlag(args[0])) {
		return 0, false
	}
	if hasHelp(args) {
		return out.text(autoHelpText()), true
	}
	a, err := parseAutoArgs(args)
	if err != nil {
		return out.failure(exitUsage, err.Error()+"\nZie --help."), true
	}
	if !a.Yes {
		return out.failure(exitUsage, "de parameter --yes ontbreekt; automatisering stelt geen vragen\nZie --help."), true
	}
	return runAuto(a, out), true
}

// runAuto voert de gekozen modus uit zonder vragen te stellen.
func runAuto(a autoArgs, out output) int {
	switch a.Mode {
	case "local":
		return headlessRun(out)
	case "instructions":
		if a.JSON {
			return out.json(struct {
				Mode string `json:"mode"`
			}{Mode: a.Mode})
		}
		return out.text("Installeer eerst Proxmox VE op een Debian 13-host; start daarna ./fosyx-installer --yes --mode local.\n")
	}
	return out.failure(exitFailure, fmt.Sprintf("modus %s is nog niet beschikbaar via automatisering", a.Mode))
}
