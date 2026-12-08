package cli

// hostCommands zijn de commando's voor hosts; ze hangen aan secretCommands().
func hostCommands() []command {
	return []command{
		{
			name: "host add",
			examples: []string{
				"app host add pve1 --address 10.0.0.5 --token-id root@pam!fosyx --token-secret-file t.txt",
				"app host add pve1 --address 10.0.0.5 --ssh-key ~/.ssh/id_ed25519",
				"app host add pve1 --address 10.0.0.5 --ssh-key - < id_ed25519",
			},
		},
		{name: "host list", examples: []string{"app host list", "app host list --json"}},
		{name: "host remove", examples: []string{"app host remove pve1"}},
	}
}

// hostMessages geeft de teksten van de host-commando's; ze hangen aan secretMessages().
func hostMessages(lang string) messages {
	if lang == "en" {
		return messages{
			"command.host add":    "register an existing Proxmox host (API token or SSH key)",
			"command.host list":   "show the registered host",
			"command.host remove": "remove a host and its secrets",
			"usage.host add":      "app host add NAME --address ADDRESS [--port PORT] (--token-id ID --token-secret-file PATH|- | --ssh-key PATH|-)",
			"usage.host list":     "app host list [--json]",
			"usage.host remove":   "app host remove NAME",
			"hostArgs":            "Give a name, --address and exactly one authentication: --token-id with --token-secret-file PATH (or -), or --ssh-key PATH (or -). Secrets as option values are not allowed.",
			"hostRead":            "Could not read the secret. Check the file or stdin; it must not be empty.",
			"hostAdded":           "host %s added",
			"hostRemoved":         "host %s removed",
			"hostNone":            "no hosts",
			"hostColName":         "NAME",
			"hostColAddress":      "ADDRESS",
			"hostColAuth":         "AUTHENTICATION",
			"hostColStatus":       "STATUS",
			"hostLimit":           "The community edition allows one host. Remove the existing host first with 'app host remove NAME'.",
			"hostExists":          "A host named %q already exists. Choose another name.",
			"hostNotFound":        "Host %q does not exist. See 'app host list'.",
			"hostInvalid":         "Invalid host: %s",
			"hostStore":           "Host storage failed:",
			"hostCheckColCheck":   "CHECK",
			"hostCheckColOutcome": "OUTCOME",
			"hostCheckColNote":    "NOTE",
			"hostCheckAdvice":     "What you can do:",
			"hostCheckFailed":     "The check of host %s failed.",
			"hostCheckSSH":        "Host %s uses an SSH key; the real adapter only checks hosts with an API token. Add the host again with --token-id, or use --adapter fake.",
		}
	}
	return messages{
		"command.host add":    "registreer een bestaande Proxmox-host (API-token of SSH-sleutel)",
		"command.host list":   "toon de geregistreerde host",
		"command.host remove": "verwijder een host en zijn geheimen",
		"usage.host add":      "app host add NAAM --address ADRES [--port POORT] (--token-id ID --token-secret-file PAD|- | --ssh-key PAD|-)",
		"usage.host list":     "app host list [--json]",
		"usage.host remove":   "app host remove NAAM",
		"hostArgs":            "Geef een naam, --address en precies één authenticatie: --token-id met --token-secret-file PAD (of -), of --ssh-key PAD (of -). Geheimen als vlagwaarde zijn niet toegestaan.",
		"hostRead":            "Het geheim lezen is mislukt. Controleer het bestand of stdin; het mag niet leeg zijn.",
		"hostAdded":           "host %s toegevoegd",
		"hostRemoved":         "host %s verwijderd",
		"hostNone":            "geen hosts",
		"hostColName":         "NAAM",
		"hostColAddress":      "ADRES",
		"hostColAuth":         "AUTHENTICATIE",
		"hostColStatus":       "STATUS",
		"hostLimit":           "De community-editie staat één host toe. Verwijder eerst de bestaande host met 'app host remove NAAM'.",
		"hostExists":          "Er bestaat al een host met de naam %q. Kies een andere naam.",
		"hostNotFound":        "Host %q bestaat niet. Zie 'app host list'.",
		"hostInvalid":         "Ongeldige host: %s",
		"hostStore":           "Host opslaan of ophalen is mislukt:",
		"hostCheckColCheck":   "CONTROLE",
		"hostCheckColOutcome": "UITKOMST",
		"hostCheckColNote":    "TOELICHTING",
		"hostCheckAdvice":     "Wat u kunt doen:",
		"hostCheckFailed":     "De controle van host %s is mislukt.",
		"hostCheckSSH":        "Host %s gebruikt een SSH-sleutel; de echte adapter controleert alleen hosts met een API-token. Voeg de host opnieuw toe met --token-id, of gebruik --adapter fake.",
	}
}
