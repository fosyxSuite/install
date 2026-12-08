package cli

// preflightCommands is het commando `preflight`.
func preflightCommands() []command {
	return []command{{
		name: "preflight",
		examples: []string{
			"app preflight --host pve1",
			"app --json preflight --host pve1",
		},
	}}
}

// preflightMessages geeft de teksten van `preflight`.
func preflightMessages(lang string) messages {
	if lang == "en" {
		return messages{
			"command.preflight":   "check whether a registered host is ready for Fosyx Core",
			"usage.preflight":     "app preflight --host NAME [--json]",
			"preflightArgs":       "Invalid use: %v. Usage: app preflight --host NAME",
			"preflightColCheck":   "CHECK",
			"preflightColOutcome": "OUTCOME",
			"preflightColNote":    "NOTE",
			"preflightFailed":     "The preflight of host %s found errors. Fix them and run 'app preflight --host %[1]s' again.",
		}
	}
	return messages{
		"command.preflight":   "controleer of een geregistreerde host klaar is voor Fosyx Core",
		"usage.preflight":     "app preflight --host NAAM [--json]",
		"preflightArgs":       "Ongeldig gebruik: %v. Gebruik: app preflight --host NAAM",
		"preflightColCheck":   "CONTROLE",
		"preflightColOutcome": "UITKOMST",
		"preflightColNote":    "TOELICHTING",
		"preflightFailed":     "De preflight van host %s heeft fouten gevonden. Los ze op en voer 'app preflight --host %[1]s' opnieuw uit.",
	}
}
