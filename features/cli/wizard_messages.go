package cli

// wizardCommands zijn de commando's van de wizard.
func wizardCommands() []command {
	return []command{{
		name: "wizard",
		examples: []string{
			"app wizard",
			"app --adapter fake wizard",
		},
	}}
}

// wizardMessages geeft de teksten van de wizard.
func wizardMessages(lang string) messages {
	if lang == "en" {
		return messages{
			"command.wizard":   "guided installation of Fosyx Core (host, checks, choices, overview, confirmation)",
			"usage.wizard":     "app [--adapter fake|real] wizard",
			"wizardIntro":      "FosyxInstaller wizard - press Enter to accept the suggestion in brackets.",
			"wizardNoTerminal": "app wizard needs a terminal. For automation use the non-interactive mode: app install --config install.json --yes (see 'app help').",
			"wizardJSON":       "app wizard is interactive and has no --json mode. For automation use: app install --config install.json --yes --json",
			"wizardAborted":    "The wizard was stopped: no more input. Nothing was changed.",
			"wizardAskSave":    "Save the configuration (without secrets) to a file? Path, or Enter to skip: ",
			"wizardSaved":      "Configuration saved to %s (no secrets in it).",
			"wizardAskGo":      "Continue and install? [y/N] ",
			"wizardNothing":    "Nothing was changed.",
			"wizardInvalid":    "That answer is not valid, try again.",
		}
	}
	return messages{
		"command.wizard":   "begeleide installatie van Fosyx Core (host, controles, keuzes, overzicht, bevestiging)",
		"usage.wizard":     "app [--adapter fake|real] wizard",
		"wizardIntro":      "FosyxInstaller-wizard - druk op Enter voor het voorstel tussen haken.",
		"wizardNoTerminal": "app wizard heeft een terminal nodig. Gebruik voor automatisering de niet-interactieve modus: app install --config install.json --yes (zie 'app help').",
		"wizardJSON":       "app wizard is interactief en kent geen --json. Gebruik voor automatisering: app install --config install.json --yes --json",
		"wizardAborted":    "De wizard is gestopt: geen invoer meer. Er is niets veranderd.",
		"wizardAskSave":    "Configuratie (zonder geheimen) opslaan in een bestand? Pad, of Enter om over te slaan: ",
		"wizardSaved":      "Configuratie opgeslagen in %s (zonder geheimen).",
		"wizardAskGo":      "Doorgaan en installeren? [j/N] ",
		"wizardNothing":    "Er is niets veranderd.",
		"wizardInvalid":    "Dat antwoord is niet geldig, probeer opnieuw.",
	}
}
