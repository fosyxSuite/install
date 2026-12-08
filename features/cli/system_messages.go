package cli

// systemCommands is het commando `system`.
func systemCommands() []command {
	return []command{{
		name: "system",
		examples: []string{
			"app system pve1",
			"app --adapter fake system pve1 --json",
		},
	}}
}

// systemMessages geeft de teksten van `system`.
func systemMessages(lang string) messages {
	if lang == "en" {
		return messages{
			"command.system":      "show the raw system measurements of a registered host",
			"usage.system":        "app system NAME [--json]",
			"systemArgs":          "Invalid use: %v. Usage: app system NAME [--json]",
			"systemColName":       "MEASUREMENT",
			"systemColValue":      "VALUE",
			"systemName.cpu":      "cpu",
			"systemName.memory":   "memory",
			"systemName.disk":     "disk",
			"systemName.network":  "network",
			"systemName.clock":    "clock",
			"systemName.dns":      "dns",
			"systemName.internet": "internet",
			"systemCores":         "%d cores",
			"systemSeconds":       "%d seconds",
			"systemOK":            "ok",
			"systemNotOK":         "not ok",
			"systemError":         "error: %s",
		}
	}
	return messages{
		"command.system":      "toon de ruwe systeemmetingen van een geregistreerde host",
		"usage.system":        "app system NAAM [--json]",
		"systemArgs":          "Ongeldig gebruik: %v. Gebruik: app system NAAM [--json]",
		"systemColName":       "METING",
		"systemColValue":      "WAARDE",
		"systemName.cpu":      "cpu",
		"systemName.memory":   "geheugen",
		"systemName.disk":     "schijf",
		"systemName.network":  "netwerk",
		"systemName.clock":    "klok",
		"systemName.dns":      "dns",
		"systemName.internet": "internet",
		"systemCores":         "%d kernen",
		"systemSeconds":       "%d seconden",
		"systemOK":            "ok",
		"systemNotOK":         "niet ok",
		"systemError":         "fout: %s",
	}
}
