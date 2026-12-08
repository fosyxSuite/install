package cli

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"fosyxinstaller/features/adapters"
)

type command struct {
	name     string
	aliases  []string
	examples []string
}

// secretInErrorExample is het voorbeeld voor het scenario dat de redactie laat zien.
const secretInErrorExample = "app --adapter fake --scenario geheim-in-fout install --config install.json --yes"

func commands() []command {
	base := []command{
		{name: "help", aliases: []string{"--help", "-h"}, examples: []string{"app help"}},
		{name: "version", aliases: []string{"--version"}, examples: []string{"app version", "app version --json"}},
		{name: "status", examples: []string{"app status", "app status --json"}},
		{
			name: "host check",
			examples: []string{
				"app --adapter fake host check demo",
				"app --adapter fake --scenario versie-te-oud host check demo",
				"FOSYX_PVE_TOKEN=... app host check --address pve.lan --token-id root@pam!fosyx pve1",
			},
		},
		{
			name: "config validate",
			examples: []string{
				"app config validate --config install.json",
				"app config validate --config - < install.json",
			},
		},
		{
			name: "config show",
			// Hersteld: het basisvoorbeeld zonder extra opties ontbrak, dat verwacht de helptest.
			examples: []string{
				"app config show --config install.json",
				"app config show --config install.json --domain a.nl",
				"app config show --config install.json --json",
			},
		},
	}
	base = append(base, withSecretExample(installCommands())...)
	base = append(base, planCommands()...)
	return append(base, secretCommands()...)
}

// withSecretExample voegt het voorbeeld van scenario geheim-in-fout toe aan 'install'.
func withSecretExample(cmds []command) []command {
	for i := range cmds {
		if cmds[i].name == "install" {
			cmds[i].examples = append(cmds[i].examples, secretInErrorExample)
		}
	}
	return cmds
}

// findCommand geeft de langste passende commandonaam en de resterende argumenten.
func findCommand(table []command, args []string) (command, []string, bool) {
	if len(args) == 0 {
		return command{}, nil, false
	}
	var match command
	consumed := 0
	for _, cmd := range table {
		path := strings.Fields(cmd.name)
		if len(path) > consumed && len(path) <= len(args) && slices.Equal(path, args[:len(path)]) {
			match, consumed = cmd, len(path)
		}
		if consumed == 0 && slices.Contains(cmd.aliases, args[0]) {
			match, consumed = cmd, 1
		}
	}
	return match, args[consumed:], consumed > 0
}

func isHelp(arg string) bool {
	return arg == "--help" || arg == "-h"
}

// pickLanguage accepteert ook localevarianten zoals en_GB.UTF-8.
func pickLanguage(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	if end := strings.IndexAny(value, "-_.@"); end >= 0 {
		value = value[:end]
	}
	if value == "en" {
		return "en"
	}
	return "nl"
}

type messages map[string]string

func translations(lang string) messages {
	msg := dutch()
	if lang == "en" {
		msg = english()
	}
	maps.Copy(msg, secretMessages(lang))
	maps.Copy(msg, installMessages(lang))
	maps.Copy(msg, planMessages(lang))
	msg["hostOptions"] = strings.ReplaceAll(msg["hostOptions"], "{scenarios}", strings.Join(adapters.ScenarioNames(), ", "))
	return msg
}

func dutch() messages {
	return messages{
		"intro":                   "FosyxInstaller - installeert Fosyx Core op een Proxmox-host.",
		"usage":                   "Gebruik",
		"commands":                "Commando's",
		"examples":                "Voorbeelden",
		"synopsis":                "app [--adapter fake|real] [--scenario NAAM|BESTAND] [--json] <commando> [opties]",
		"exitCodes":               "Exitcodes: 0 gelukt, 1 fout, 2 verkeerd gebruik.",
		"helpHint":                "Zie 'app help'.",
		"unknown":                 "onbekend commando %q",
		"unexpected":              "onverwacht argument %q voor 'app %s'",
		"writeFailure":            "Uitvoer schrijven is mislukt.",
		"hostFlagError":           "Ongeldige optie voor 'app host check': %v. Zie 'app host check --help'.",
		"command.help":            "toon deze hulp",
		"command.version":         "toon de versie",
		"command.status":          "toon het aantal lokale installaties",
		"command.host check":      "controleer versie, rechten, opslag en netwerk van een host",
		"command.config validate": "controleer de installatieconfiguratie",
		"command.config show":     "toon de samengevoegde installatieconfiguratie",
		"usage.help":              "app help",
		"usage.version":           "app version [--json]",
		"usage.status":            "app status [--json]",
		"usage.host check":        "app [--adapter fake|real] [--scenario NAAM|BESTAND] [--json] host check [opties] NAAM",
		"usage.config validate":   "app config validate --config PAD|- [opties] [--json]",
		"usage.config show":       "app config show --config PAD|- [opties] [--json]",
		"configFlagError":         "Gebruik --config met een bestandspad of - voor stdin en controleer de opties.",
		"configReadError":         "Configuratie lezen is mislukt. Controleer het bestandspad, de leesrechten of stdin.",
		"configJSON":              "Gebruik één geldig JSON-object met een JSON-object voor admin.",
		"configField":             "Het JSON-bestand bevat een onbekend of dubbel veld. Vergelijk het met het voorbeeld.",
		"configPassword":          "Een wachtwoord in het bestand is niet toegestaan. Gebruik admin.password_ref met secret:, file: of env:.",
		"configMissing":           "Verplicht veld %q ontbreekt.",
		"configValue":             "Veld %q heeft een ongeldige waarde. Vergelijk het met het voorbeeld.",
		"configNetwork":           "Kies DHCP of een statisch ip. Gebruik dhcp: false bij een statisch adres.",
		"configRef":               "Gebruik bij admin.password_ref een geldige verwijzing met secret:, file: of env:.",
		"configExample":           "Voorbeeld van install.json",
		"configValid":             "configuratie geldig",
		"configHeading":           "Installatieconfiguratie",
		"configOptions": `Gebruik - als pad om JSON van stdin te lezen.
Overschrijven: --host, --storage, --bridge, --ip, --dhcp[=false],
--name, --domain, --admin en --admin-password-ref.
Gebruik voor --admin-password-ref secret:NAAM, file:PAD of env:VARIABELE.`,
		"hostOptions": `Opties voor 'host check' (voor de naam):
  --address ADRES          adres van de host (standaard: NAAM)
  --token-id ID            API-token-id, bv. root@pam!fosyx (geheim via FOSYX_PVE_TOKEN)
  --node NODE              Proxmox-node (standaard: pve)
  --cert-fingerprint HEX  SHA-256 van het servercertificaat (optioneel)

Adapter: --adapter of APP_ADAPTER (fake of real, standaard real).
Scenario (alleen fake): --scenario of APP_SCENARIO; bestand of een van
{scenarios}.`,
	}
}

func english() messages {
	return messages{
		"intro":                   "FosyxInstaller - installs Fosyx Core on a Proxmox host.",
		"usage":                   "Usage",
		"commands":                "Commands",
		"examples":                "Examples",
		"synopsis":                "app [--adapter fake|real] [--scenario NAME|FILE] [--json] <command> [options]",
		"exitCodes":               "Exit codes: 0 success, 1 failure, 2 incorrect usage.",
		"helpHint":                "See 'app help'.",
		"unknown":                 "unknown command %q",
		"unexpected":              "unexpected argument %q for 'app %s'",
		"writeFailure":            "Could not write output.",
		"hostFlagError":           "Invalid option for 'app host check': %v. See 'app host check --help'.",
		"command.help":            "show this help",
		"command.version":         "show the version",
		"command.status":          "show the local installation count",
		"command.host check":      "check a host's version, privileges, storage and network",
		"command.config validate": "validate the installation configuration",
		"command.config show":     "show the merged installation configuration",
		"usage.help":              "app help",
		"usage.version":           "app version [--json]",
		"usage.status":            "app status [--json]",
		"usage.host check":        "app [--adapter fake|real] [--scenario NAME|FILE] [--json] host check [options] NAME",
		"usage.config validate":   "app config validate --config PATH|- [options] [--json]",
		"usage.config show":       "app config show --config PATH|- [options] [--json]",
		"configFlagError":         "Use --config with a file path or - for stdin, and check the options.",
		"configReadError":         "Could not read the configuration. Check the file path, permissions or stdin.",
		"configJSON":              "Use one valid JSON object with a JSON object for admin.",
		"configField":             "The JSON file has an unknown or duplicate field. Compare it with the example.",
		"configPassword":          "Passwords are forbidden in the file. Use admin.password_ref with secret:, file: or env:.",
		"configMissing":           "Required field %q is missing.",
		"configValue":             "Field %q has an invalid value. Compare it with the example.",
		"configNetwork":           "Choose DHCP or a static ip address. Use dhcp: false for a static address.",
		"configRef":               "Use a valid reference in admin.password_ref with secret:, file: or env:.",
		"configExample":           "Example of install.json",
		"configValid":             "configuration valid",
		"configHeading":           "Installation configuration",
		"configOptions": `Use - as the path to read JSON from stdin.
Overrides: --host, --storage, --bridge, --ip, --dhcp[=false],
--name, --domain, --admin and --admin-password-ref.
For --admin-password-ref use secret:NAME, file:PATH or env:VARIABLE.`,
		"hostOptions": `Options for 'host check' (before the name):
  --address ADDRESS        host address (default: NAME)
  --token-id ID            API token ID, e.g. root@pam!fosyx (secret via FOSYX_PVE_TOKEN)
  --node NODE              Proxmox node (default: NAME)
  --cert-fingerprint HEX  SHA-256 fingerprint of the server certificate (optional)

Adapter: --adapter or APP_ADAPTER (fake or real, default real).
Scenario (fake only): --scenario or APP_SCENARIO; a file or one of
{scenarios}.`,
	}
}

func commandTable(table []command, msg messages) string {
	width := 0
	for _, cmd := range table {
		width = max(width, len(cmd.name))
	}
	var out strings.Builder
	for _, cmd := range table {
		fmt.Fprintf(&out, "  %-*s  %s\n", width, cmd.name, msg["command."+cmd.name])
	}
	return out.String()
}

func helpText(table []command, msg messages) string {
	var out strings.Builder
	fmt.Fprintf(&out, "%s\n\n%s:\n  %s\n\n%s:\n%s\n%s\n\n%s\n\n%s:\n",
		msg["intro"], msg["usage"], msg["synopsis"], msg["commands"], commandTable(table, msg),
		msg["hostOptions"], msg["fakeEnvHelp"], msg["examples"])
	for _, cmd := range table {
		for _, example := range cmd.examples {
			fmt.Fprintln(&out, example)
		}
	}
	fmt.Fprintf(&out, "\n%s\n", msg["exitCodes"])
	return out.String()
}

func commandHelp(cmd command, msg messages) string {
	var out strings.Builder
	fmt.Fprintf(&out, "%s\n\n%s:\n  %s\n", msg["command."+cmd.name], msg["usage"], msg["usage."+cmd.name])
	switch cmd.name {
	case "host check":
		fmt.Fprintf(&out, "\n%s\n", msg["hostOptions"])
	case "config validate", "config show":
		fmt.Fprintf(&out, "\n%s\n\n%s\n%s\n", msg["configOptions"], msg["configExample"], configExample)
	case "install":
		fmt.Fprintf(&out, "\n%s\n\n%s\n\n%s\n\n%s\n%s\n", msg["installOptions"], msg["fakeEnvHelp"], msg["configOptions"], msg["configExample"], configExample)
	}
	fmt.Fprintf(&out, "\n%s:\n%s\n", msg["examples"], strings.Join(cmd.examples, "\n"))
	return out.String()
}
