package cli

func licenseCommands() []command {
	return []command{
		{name: "license set", examples: []string{"app license set sleutel.txt", "app license set - < sleutel.txt"}},
		{name: "license show", examples: []string{"app license show", "app license show --json"}},
	}
}

// licenseMessages: teksten van de licentie-commando's en de hostlimiet-meldingen.
func licenseMessages(lang string) messages {
	if lang == "en" {
		return messages{
			"command.license set":  "store and check an Enterprise license key (enables several hosts)",
			"command.license show": "show the active license",
			"usage.license set":    "app license set FILE|-",
			"usage.license show":   "app license show [--json]",
			"licenseInfo":          "Customer: %s\nExpires: %s\nMax. nodes: %d\n",
			"licenseNone":          "No valid license key: community edition (one host, one node).\n",
			"licenseInvalid":       "License key rejected: %s",
			"licenseRead":          "Could not read the license key. Check the file or stdin.",
			"licenseStore":         "Storing the license key failed:",
			"licenseArgs":          "Give exactly one file name, or - for stdin.",
			"licenseReasonKey":     "no public key: set APP_LICENSE_PUBKEY (hex)",
			"licenseReasonFormat":  "the key does not have the form payload.signature",
			"licenseReasonSig":     "the signature does not match (forged or damaged key)",
			"licenseReasonExpired": "the key has expired",
			"licenseReasonData":    "the key contains invalid data",
			"licenseReasonNone":    "no license key stored",
			"hostLimitNoLicense":   "The community edition allows one host (één host). A license key is needed for more hosts: see 'app license set FILE'. Or remove the existing host with 'app host remove NAME'.",
			"hostLimitLicense":     "The maximum number of hosts of your license key is reached. Remove a host first with 'app host remove NAME'.",
		}
	}
	return messages{
		"command.license set":  "licentiesleutel opslaan en controleren (zet meerdere hosts aan)",
		"command.license show": "toon de actieve licentie",
		"usage.license set":    "app license set BESTAND|-",
		"usage.license show":   "app license show [--json]",
		"licenseInfo":          "Klant: %s\nVervaldatum: %s\nMaximaal aantal nodes: %d\n",
		"licenseNone":          "Geen geldige licentiesleutel: community-editie (één host, één node).\n",
		"licenseInvalid":       "Licentiesleutel afgewezen: %s",
		"licenseRead":          "De licentiesleutel kon niet worden gelezen. Controleer het bestand of stdin.",
		"licenseStore":         "De licentiesleutel opslaan is mislukt:",
		"licenseArgs":          "Geef precies één bestandsnaam, of - voor stdin.",
		"licenseReasonKey":     "geen publieke sleutel: stel APP_LICENSE_PUBKEY in (hex)",
		"licenseReasonFormat":  "de sleutel heeft niet de vorm payload.handtekening",
		"licenseReasonSig":     "de handtekening klopt niet (vervalste of beschadigde sleutel)",
		"licenseReasonExpired": "de sleutel is verlopen",
		"licenseReasonData":    "de sleutel bevat ongeldige gegevens",
		"licenseReasonNone":    "er is geen licentiesleutel opgeslagen",
		"hostLimitNoLicense":   "De community-editie staat één host toe. Voor meer hosts is een licentiesleutel nodig: zie 'app license set BESTAND'. Of verwijder eerst de bestaande host met 'app host remove NAAM'.",
		"hostLimitLicense":     "Het maximum aantal hosts van uw licentiesleutel is bereikt. Verwijder eerst een host met 'app host remove NAAM'.",
	}
}
