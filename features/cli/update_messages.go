package cli

// updateCommands is het commando `update`.
func updateCommands() []command {
	return []command{{
		name: "update",
		examples: []string{
			"app update --dry-run --adapter fake",
			"app update --yes --adapter fake",
			"app update --yes --json --adapter fake",
		},
	}}
}

// updateMessages geeft de teksten van `update`.
func updateMessages(lang string) messages {
	if lang == "en" {
		return messages{
			"command.update":        "update Fosyx Core with a health check and rollback",
			"usage.update":          "app update [--dry-run] [--yes] [--json] [--adapter fake|real]",
			"updateArgs":            "Use --dry-run to see the plan, or --yes to update without asking.",
			"updatePlanHead":        "Fosyx Core update (dry-run, nothing is changed):",
			"updateCurrent":         "Current version: %s",
			"updateLatest":          "New version:     %s",
			"updateUpToDate":        "Fosyx Core is already up to date (%s).",
			"updateStep.snapshot":   "Take a snapshot of the container",
			"updateStep.upgrade":    "Update Fosyx Core",
			"updateStep.health":     "Run the health check",
			"updateDone":            "Fosyx Core was updated from %s to %s and is healthy.",
			"updateRolledBack":      "The update failed and was rolled back to %s.",
			"updateRollbackFailed":  "The update failed and rolling back also failed. Restore the snapshot by hand.",
			"updateFailed":          "The update did not start: %s",
			"updateCause":           "Cause: %s",
			"updateRollbackWarning": "Warning: rolling back failed: %s",
			"updateRealUnsupported": "Updating works only on the fake host (--adapter fake); there is no real Core adapter yet.",
		}
	}
	return messages{
		"command.update":        "werk Fosyx Core bij met gezondheidscontrole en terugdraaien",
		"usage.update":          "app update [--dry-run] [--yes] [--json] [--adapter fake|real]",
		"updateArgs":            "Gebruik --dry-run voor het plan, of --yes om zonder vragen bij te werken.",
		"updatePlanHead":        "Fosyx Core bijwerken (dry-run, er verandert niets):",
		"updateCurrent":         "Huidige versie: %s",
		"updateLatest":          "Nieuwe versie:  %s",
		"updateUpToDate":        "Fosyx Core is al bijgewerkt (%s).",
		"updateStep.snapshot":   "Momentopname van de container maken",
		"updateStep.upgrade":    "Fosyx Core bijwerken",
		"updateStep.health":     "Gezondheidscontrole uitvoeren",
		"updateDone":            "Fosyx Core is bijgewerkt van %s naar %s en is gezond.",
		"updateRolledBack":      "De update is mislukt en teruggedraaid naar %s.",
		"updateRollbackFailed":  "De update is mislukt en terugdraaien mislukte ook. Zet de momentopname met de hand terug.",
		"updateFailed":          "De update is niet gestart: %s",
		"updateCause":           "Oorzaak: %s",
		"updateRollbackWarning": "Waarschuwing: terugdraaien is mislukt: %s",
		"updateRealUnsupported": "Bijwerken werkt alleen op de nephost (--adapter fake); er is nog geen echte Core-adapter.",
	}
}
