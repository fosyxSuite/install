package cli

// dryRunMessages geeft de teksten van `install --dry-run` in de gekozen taal.
func dryRunMessages(lang string) messages {
	if lang == "en" {
		return messages{
			"dryRunNeedsConfig":     "Use: app install --dry-run --config PATH [--host H] [--storage S] [--bridge B] [--ip IP] [--gateway GW] [--name N] [--domain D]",
			"dryRunConfigRead":      "The configuration file %s cannot be read. Check the path and permissions.",
			"dryRunConfigInvalid":   "The configuration file is invalid: %v. Fix the file and try again.",
			"dryRunMissingHost":     "No host given. Set \"host\" in the configuration file or pass --host.",
			"dryRunPreflightFailed": "The preflight found errors (see the overview above). Fix them before installing.",
			"dryRunPreflight":       "Preflight",
			"dryRunSteps":           "Steps",
			"dryRunNoParams":        "(no parameters)",
			"installUnavailable":    "The real installation is not available yet with this configuration file. Use `app install --dry-run --config PATH` for the overview.",
			"fakeEnvHelp": "Test mode variables (only with --adapter fake; they change what the fake host reports):\n" +
				"  APP_FAKE_MEMORY_MB=N     memory of the fake host in MB (below the minimum the preflight 'geheugen' fails)\n" +
				"  APP_FAKE_CLOCKDIFF=SEC   clock difference with the fake host in seconds (too large gives a warning)\n" +
				"Example (preflight error, exit code 1; sample file: features/cli/examples/install-dryrun.json):\n" +
				"  APP_FAKE_MEMORY_MB=2048 app --adapter fake install --dry-run --config install-dryrun.json",
		}
	}
	return messages{
		"dryRunNeedsConfig":     "Gebruik: app install --dry-run --config PAD [--host H] [--storage S] [--bridge B] [--ip IP] [--gateway GW] [--name N] [--domain D]",
		"dryRunConfigRead":      "Het configuratiebestand %s kan niet worden gelezen. Controleer het pad en de rechten.",
		"dryRunConfigInvalid":   "Het configuratiebestand is ongeldig: %v. Verbeter het bestand en probeer opnieuw.",
		"dryRunMissingHost":     "Geen host opgegeven. Zet \"host\" in het configuratiebestand of geef --host mee.",
		"dryRunPreflightFailed": "De preflight heeft fouten gevonden (zie het overzicht hierboven). Los ze op voordat u installeert.",
		"dryRunPreflight":       "Preflight",
		"dryRunSteps":           "Stappen",
		"dryRunNoParams":        "(geen parameters)",
		"installUnavailable":    "De echte installatie is nog niet beschikbaar met dit configuratiebestand. Gebruik `app install --dry-run --config PAD` voor het overzicht.",
		"fakeEnvHelp": "Testmodus-variabelen (alleen met --adapter fake; ze bepalen wat de nephost meldt):\n" +
			"  APP_FAKE_MEMORY_MB=N     geheugen van de nephost in MB (te weinig laat de preflight 'geheugen' falen)\n" +
			"  APP_FAKE_CLOCKDIFF=SEC   klokverschil met de nephost in seconden (te groot geeft een waarschuwing)\n" +
			"Voorbeeld (preflight-fout, exitcode 1; voorbeeldbestand: features/cli/examples/install-dryrun.json):\n" +
			"  APP_FAKE_MEMORY_MB=2048 app --adapter fake install --dry-run --config install-dryrun.json",
	}
}
