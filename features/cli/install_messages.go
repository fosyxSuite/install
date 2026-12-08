package cli

import (
	"strings"

	"fosyxinstaller/features/adapters"
)

// installCommands is het commando om Fosyx Core te installeren.
func installCommands() []command {
	return []command{
		{
			name: "install",
			examples: []string{
				"app install --config install.json --yes",
				"app install",
				"app install --restart --yes",
				"app --adapter fake --scenario database-faalt install --config install.json --yes",
				"app --adapter fake --scenario terugdraaien-faalt install --config install.json --yes",
				"FOSYX_PVE_TOKEN=... app install --config install.json --token-id root@pam!fosyx --yes",
			},
		},
	}
}

// installMessages geeft de teksten van 'install' in de gekozen taal.
// Plaatsaanduidingen {vmid}, {name} en {step} worden door de opmaakfuncties ingevuld.
func installMessages(lang string) messages {
	scenarios := strings.Join(adapters.ScenarioNames(), ", ")
	if lang == "en" {
		return messages{
			"command.install":         "install Fosyx Core in an LXC container on the host (resumes where it stopped)",
			"usage.install":           "app [--adapter fake|real] [--scenario NAME|FILE] [--json] install [--config PATH|-] [--yes] [--restart] [options]",
			"installOptions":          "Options for 'install' (besides the configuration options):\n  --yes                    confirm a new installation or a restart (the tool never asks unless stdin is a terminal)\n  --restart                start over: first remove what the previous attempt created (asks for confirmation or needs --yes)\n  --token-id ID            API token ID, e.g. root@pam!fosyx (secret via FOSYX_PVE_TOKEN)\n  --node NODE              Proxmox node (default: pve)\n  --cert-fingerprint HEX   SHA-256 fingerprint of the server certificate (optional)\n\nRunning 'app install' again continues an interrupted or failed installation at the first step that did not succeed\n(the configuration is remembered, so --config and --yes are not needed). For a finished installation it checks every\nstep and repairs what differs, for example a container that was removed.\nOn failure stderr shows what failed, the cause and what to do next; exit code 1. Steps that succeeded stay in place.\nCtrl-C leaves a consistent state; run 'app install' again to continue.\nIf rolling back or cleaning up fails, a separate 'Warning: rollback failed' (after a blank line) says what to do by hand; exit code 1.\nThe fake host (--adapter fake) remembers its containers in fake-host.json next to the database; remove an entry there to see 'app install' recreate it.\nBuilt-in scenarios for the fake host (--scenario): " + scenarios + ".\n'terugdraaien-faalt' (alias 'rollback-faalt') fails the database step and then the removal of the container, so the rollback itself fails.",
			"installNeedsYes":         "Confirm the installation with --yes; without it nothing is changed and nothing is asked.",
			"installNeedsConfig":      "There is no earlier installation to continue. Pass the configuration with --config PATH.",
			"installState":            "Reading or saving the installation state failed. Check the database path and write permissions:",
			"installDone":             "Fosyx Core is installed in container %d (%s).",
			"installAlready":          "Fosyx Core is already installed and healthy.",
			"installURL":              "URL: %s",
			"installInterrupted":      "Installation interrupted. What already succeeded stays in place; run 'app install' again to continue.",
			"restartNeedsYes":         "Starting over removes the container the previous attempt created. Confirm with --yes; without it nothing is changed.",
			"restartPrompt":           "Starting over first removes container %d (%s) made by the previous attempt. Continue? [yes/no] ",
			"restartFailed":           "Starting over stopped: the previous attempt could not be fully cleaned up.",
			"installWhat":             "Installation failed: step %q (%s) did not succeed.",
			"installWhy":              "Cause: %s",
			"installNext":             "Next: %s",
			"installUnknownCause":     "unknown",
			"installClean":            "What already succeeded stays in place; 'app install' continues at the failed step.",
			"warnHeading":             "Warning: rollback failed. Manual cleanup is needed:",
			"warnReason":              "Reason: %s",
			"stepStatus.done":         "done",
			"stepStatus.already_done": "skipped (already done)",
			"step.create-container":   "create container",
			"step.start-container":    "start container",
			"step.database":           "set up database",
			"next.create-container":   "Check that container ID {vmid} is free and that the storage and network bridge exist, then run 'app install' again with the same --config and --yes.",
			"next.start-container":    "Check the logs of the Proxmox host, then run 'app install' again with the same --config and --yes.",
			"next.database":           "Check the database and the network connection of container {vmid}, then run 'app install' again with the same --config and --yes.",
			"next.default":            "Fix the cause and run 'app install' again with the same --config and --yes.",
			"warn.create-container":   "remove container {vmid} by hand (name: {name}) on the Proxmox host: pct stop {vmid} and then pct destroy {vmid}.",
			"warn.start-container":    "check container {vmid} ({name}) and stop it by hand on the Proxmox host: pct stop {vmid}.",
			"warn.default":            "check step {step} by hand on the Proxmox host (container {vmid}).",
		}
	}
	return messages{
		"command.install":         "installeer Fosyx Core in een LXC-container op de host (vervolgt waar het stopte)",
		"usage.install":           "app [--adapter fake|real] [--scenario NAAM|BESTAND] [--json] install [--config PAD|-] [--yes] [--restart] [opties]",
		"installOptions":          "Opties voor 'install' (naast de configuratie-opties):\n  --yes                    bevestig een nieuwe installatie of opnieuw beginnen (er wordt alleen gevraagd als stdin een terminal is)\n  --restart                begin opnieuw: eerst wordt opgeruimd wat de vorige poging maakte (vraagt bevestiging of --yes)\n  --token-id ID            API-token-id, bv. root@pam!fosyx (geheim via FOSYX_PVE_TOKEN)\n  --node NODE              Proxmox-node (standaard: pve)\n  --cert-fingerprint HEX   SHA-256 van het servercertificaat (optioneel)\n\n'app install' opnieuw uitvoeren vervolgt een onderbroken of mislukte installatie bij de eerste stap die niet slaagde\n(de configuratie wordt onthouden, dus --config en --yes zijn dan niet nodig). Bij een voltooide installatie controleert het\nelke stap en herstelt het wat afwijkt, bijvoorbeeld een verwijderde container.\nBij een fout toont stderr wat mislukte, de oorzaak en wat u nu kunt doen; exitcode 1. Stappen die slaagden blijven staan.\nOnderbreken met Ctrl-C laat een consistente toestand achter; voer 'app install' opnieuw uit om te vervolgen.\nMislukt het terugdraaien of opruimen, dan volgt na een lege regel een aparte 'Waarschuwing: terugdraaien mislukt' met wat u handmatig moet doen; exitcode 1.\nDe nephost (--adapter fake) onthoudt zijn containers in fake-host.json naast de database; verwijder daaruit een regel om te zien dat 'app install' hem opnieuw maakt.\nIngebouwde scenario's voor de nephost (--scenario): " + scenarios + ".\n'terugdraaien-faalt' (alias 'rollback-faalt') laat de databasestap falen en daarna ook het verwijderen van de container, zodat het terugdraaien zelf mislukt.",
		"installNeedsYes":         "Bevestig de installatie met --yes; zonder bevestiging wordt er niets aangepast en wordt er niets gevraagd.",
		"installNeedsConfig":      "Er is geen eerdere installatie om te vervolgen. Geef de configuratie mee met --config PAD.",
		"installState":            "Installatiestatus lezen of bewaren is mislukt. Controleer het databasepad en de schrijfrechten:",
		"installDone":             "Fosyx Core is geïnstalleerd in container %d (%s).",
		"installAlready":          "Fosyx Core is al geïnstalleerd en gezond.",
		"installURL":              "URL: %s",
		"installInterrupted":      "Installatie onderbroken. Wat al gelukt is blijft staan; voer 'app install' opnieuw uit om te vervolgen.",
		"restartNeedsYes":         "Opnieuw beginnen verwijdert de container van de vorige poging. Bevestig met --yes; zonder bevestiging wordt er niets aangepast.",
		"restartPrompt":           "Opnieuw beginnen verwijdert eerst container %d (%s) van de vorige poging. Doorgaan? [ja/nee] ",
		"restartFailed":           "Opnieuw beginnen is gestopt: de vorige poging kon niet volledig worden opgeruimd.",
		"installWhat":             "Installatie mislukt: stap %q (%s) is niet gelukt.",
		"installWhy":              "Oorzaak: %s",
		"installNext":             "Wat nu: %s",
		"installUnknownCause":     "onbekend",
		"installClean":            "Wat al gelukt is blijft staan; 'app install' vervolgt bij de mislukte stap.",
		"warnHeading":             "Waarschuwing: terugdraaien mislukt. Handmatig opruimen is nodig:",
		"warnReason":              "Reden: %s",
		"stepStatus.done":         "uitgevoerd",
		"stepStatus.already_done": "overgeslagen (al klaar)",
		"step.create-container":   "container aanmaken",
		"step.start-container":    "container starten",
		"step.database":           "database inrichten",
		"next.create-container":   "Controleer of container-id {vmid} vrij is en of de opslag en netwerkbridge bestaan, en voer 'app install' daarna opnieuw uit met dezelfde --config en --yes.",
		"next.start-container":    "Controleer de logboeken van de Proxmox-host en voer 'app install' daarna opnieuw uit met dezelfde --config en --yes.",
		"next.database":           "Controleer de database en de netwerkverbinding van container {vmid} en voer 'app install' daarna opnieuw uit met dezelfde --config en --yes.",
		"next.default":            "Los de oorzaak op en voer 'app install' opnieuw uit met dezelfde --config en --yes.",
		"warn.create-container":   "verwijder container {vmid} handmatig (naam: {name}) op de Proxmox-host: pct stop {vmid} en daarna pct destroy {vmid}.",
		"warn.start-container":    "controleer container {vmid} ({name}) en stop hem handmatig op de Proxmox-host: pct stop {vmid}.",
		"warn.default":            "controleer stap {step} handmatig op de Proxmox-host (container {vmid}).",
	}
}
