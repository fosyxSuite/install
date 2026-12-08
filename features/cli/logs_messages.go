package cli

// logsCommands is het commando `logs`.
func logsCommands() []command {
	return []command{{
		name:     "logs",
		examples: []string{"app logs", "app logs --json"},
	}}
}

// logsMessages geeft de teksten van `logs`.
func logsMessages(lang string) messages {
	if lang == "en" {
		return messages{
			"command.logs": "show the log of the last installation (secrets masked)",
			"usage.logs":   "app logs [--json]",
			"logsNone":     "No log found.",
			"logsFailed":   "Could not read the log: %v",
		}
	}
	return messages{
		"command.logs": "toon het logboek van de laatste installatie (geheimen gemaskeerd)",
		"usage.logs":   "app logs [--json]",
		"logsNone":     "Geen logboek gevonden.",
		"logsFailed":   "Het logboek kan niet worden gelezen: %v",
	}
}
