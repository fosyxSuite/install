package cli

// planCommands zijn de commando's voor het installatieplan.
func planCommands() []command {
	return []command{
		{
			name: "plan",
			examples: []string{
				"app --adapter fake plan --host pve1 --storage local-lvm --bridge vmbr0 --dhcp --name fosyx-core --domain fosyx.example",
				"app plan --host pve1 --storage local-lvm --bridge vmbr0 --ip 192.168.1.50/24 --gateway 192.168.1.1 --name fosyx-core --domain fosyx.example",
				"app plan --config plan.json --name fosyx-core --json",
			},
		},
		{name: "plan show", examples: []string{"app plan show", "app plan show --json"}},
	}
}

// planMessages geeft de teksten van de plan-commando's.
func planMessages(lang string) messages {
	if lang == "en" {
		return messages{
			"command.plan":      "record the installation choices (host, storage, bridge, network, name, domain)",
			"command.plan show": "show the stored installation plan",
			"usage.plan":        "app [--adapter fake|real] plan [--host H] [--storage S] [--bridge B] [--dhcp | --ip CIDR --gateway IP] [--name N] [--domain D] [--config FILE] [--json]",
			"usage.plan show":   "app plan show [--json]",
			"planArgs":          "Use only the options --host, --storage, --bridge, --dhcp, --ip, --gateway, --name, --domain and --config (JSON or YAML file; an option wins over the file).",
			"planRead":          "Could not read the plan file. Check the path and the read permissions.",
			"planStore":         "Saving or reading the plan failed:",
			"planNone":          "There is no stored plan. Run 'app plan' first, for example: app plan --host pve1 --storage local-lvm --bridge vmbr0 --dhcp --name fosyx-core --domain fosyx.example",
			"planHeading":       "Installation plan",
			"planLabelHost":     "Host",
			"planLabelStorage":  "Storage",
			"planLabelBridge":   "Bridge",
			"planLabelNetwork":  "Network",
			"planLabelGateway":  "Gateway",
			"planLabelName":     "Name",
			"planLabelDomain":   "Domain",
			"planDHCP":          "DHCP",
			"planAskStorage":    "Use storage %s? [y/N] ",
			"planAskBridge":     "Use bridge %s? [y/N] ",
			"planDeclined":      "Nothing was saved. Run 'app plan' again with --storage and --bridge.",
		}
	}
	return messages{
		"command.plan":      "leg de installatiekeuzes vast (host, opslag, bridge, netwerk, naam, domein)",
		"command.plan show": "toon het opgeslagen installatieplan",
		"usage.plan":        "app [--adapter fake|real] plan [--host H] [--storage S] [--bridge B] [--dhcp | --ip CIDR --gateway IP] [--name N] [--domain D] [--config BESTAND] [--json]",
		"usage.plan show":   "app plan show [--json]",
		"planArgs":          "Gebruik alleen de opties --host, --storage, --bridge, --dhcp, --ip, --gateway, --name, --domain en --config (JSON- of YAML-bestand; een vlag gaat boven het bestand).",
		"planRead":          "Het planbestand lezen is mislukt. Controleer het pad en de leesrechten.",
		"planStore":         "Het plan opslaan of ophalen is mislukt:",
		"planNone":          "Er is geen opgeslagen plan. Voer eerst 'app plan' uit, bijvoorbeeld: app plan --host pve1 --storage local-lvm --bridge vmbr0 --dhcp --name fosyx-core --domain fosyx.example",
		"planHeading":       "Installatieplan",
		"planLabelHost":     "Host",
		"planLabelStorage":  "Opslag",
		"planLabelBridge":   "Bridge",
		"planLabelNetwork":  "Netwerk",
		"planLabelGateway":  "Gateway",
		"planLabelName":     "Naam",
		"planLabelDomain":   "Domein",
		"planDHCP":          "DHCP",
		"planAskStorage":    "Opslag %s gebruiken? [j/N] ",
		"planAskBridge":     "Bridge %s gebruiken? [j/N] ",
		"planDeclined":      "Er is niets opgeslagen. Voer 'app plan' opnieuw uit met --storage en --bridge.",
	}
}
