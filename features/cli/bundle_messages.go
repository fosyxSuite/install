package cli

// bundleCommands zijn `bundle` (alleen gebruiksaanwijzing), `bundle create` en `bundle verify`.
func bundleCommands() []command {
	return []command{{
		name: "bundle",
		examples: []string{
			"app bundle create --template sjabloon.tar.zst --core core.tar --dbm dbm.tar --out bundel.tar",
			"app bundle verify bundel.tar",
			"app bundle verify bundel.tar --json",
		},
	}, {
		name: "bundle create",
		examples: []string{
			"app bundle create --template sjabloon.tar.zst --core core.tar --dbm dbm.tar --out bundel.tar",
		},
	}, {
		name: "bundle verify",
		examples: []string{
			"app install --offline --bundle bundel.tar --dry-run",
			"app install --offline --bundle bundel.tar --config install.json --yes",
		},
	}}
}

// bundleMessages geeft de teksten van de offline-bundel in de gekozen taal.
func bundleMessages(lang string) messages {
	if lang == "en" {
		return messages{
			"command.bundle":        "create and check offline bundles",
			"usage.bundle":          "app bundle create --template FILE --core FILE --dbm FILE --out BUNDLE.tar\n  app [--json] bundle verify BUNDLE.tar",
			"command.bundle create": "create an offline bundle from a template, Core and DBM file",
			"usage.bundle create":   "app [--json] bundle create --template FILE --core FILE --dbm FILE --out BUNDLE.tar",
			"command.bundle verify": "check the checksums of an offline bundle",
			"usage.bundle verify":   "app [--json] bundle verify BUNDLE.tar",
			"bundleCreateUsage":     "Usage: app bundle create --template FILE --core FILE --dbm FILE --out BUNDLE.tar",
			"bundleReadFile":        "Cannot read file %s. Check the path and permissions.",
			"bundleWriteFail":       "Cannot write bundle %s. Check the path and permissions.",
			"bundleCreated":         "Bundle written: %s (%d files).",
			"bundleUsage":           "Usage: app bundle verify BUNDLE.tar",
			"bundleOK":              "Bundle is fine: %d files checked.",
			"bundleBad":             "Bundle is damaged or incomplete. Fetch or build the bundle again.",
			"bundleItemOK":          "ok",
			"bundleItemBad":         "FAIL",
			"bundleOpen":            "Cannot read bundle %s. Check the path and permissions.",
			"offlineNoInternet":     "Offline installation: no internet needed; everything comes from the bundle.",
			"offlineBundle":         "Bundle: %s",
			"offlineRefused":        "Offline installation refused: bundle %s is damaged or incomplete.",
			"offlineNeedsBundle":    "Use --offline together with --bundle PATH.",
		}
	}
	return messages{
		"command.bundle":        "maak en controleer offline-bundels",
		"usage.bundle":          "app bundle create --template BESTAND --core BESTAND --dbm BESTAND --out BUNDEL.tar\n  app [--json] bundle verify BUNDEL.tar",
		"command.bundle create": "maak een offline-bundel van een sjabloon-, Core- en DBM-bestand",
		"usage.bundle create":   "app [--json] bundle create --template BESTAND --core BESTAND --dbm BESTAND --out BUNDEL.tar",
		"command.bundle verify": "controleer de controlesommen van een offline-bundel",
		"usage.bundle verify":   "app [--json] bundle verify BUNDEL.tar",
		"bundleCreateUsage":     "Gebruik: app bundle create --template BESTAND --core BESTAND --dbm BESTAND --out BUNDEL.tar",
		"bundleReadFile":        "Bestand %s kan niet worden gelezen. Controleer het pad en de leesrechten.",
		"bundleWriteFail":       "Bundel %s kan niet worden geschreven. Controleer het pad en de schrijfrechten.",
		"bundleCreated":         "Bundel geschreven: %s (%d bestanden).",
		"bundleUsage":           "Gebruik: app bundle verify BUNDEL.tar",
		"bundleOK":              "Bundel in orde: %d bestanden gecontroleerd.",
		"bundleBad":             "Bundel is beschadigd of onvolledig. Haal de bundel opnieuw op of bouw hem opnieuw.",
		"bundleItemOK":          "ok",
		"bundleItemBad":         "FOUT",
		"bundleOpen":            "Bundel %s kan niet worden gelezen. Controleer het pad en de leesrechten.",
		"offlineNoInternet":     "Offline installatie: geen internet nodig; alles komt uit de bundel.",
		"offlineBundle":         "Bundel: %s",
		"offlineRefused":        "Offline installatie geweigerd: bundel %s is beschadigd of onvolledig.",
		"offlineNeedsBundle":    "Gebruik --offline samen met --bundle PAD.",
	}
}
