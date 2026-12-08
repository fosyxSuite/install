package cli

// proxmoxMessages geeft de teksten van `app proxmox install`; run.go voegt ze toe aan de berichten.
func proxmoxMessages(lang string) messages {
	if lang == "en" {
		return messages{
			"command.proxmox install":        "install Proxmox VE on this or a remote Debian machine and register it as host",
			"usage.proxmox install":          "app proxmox install (--local | --ssh USER@ADDRESS --hostkey-fingerprint SHA256:...) [--identity FILE] [--dry-run] [--name NAME] [--adapter fake|real] [--json]",
			"proxmoxArgs":                    "Use --local, or --ssh USER@ADDRESS together with --hostkey-fingerprint. Options: --dry-run, --name NAME, --identity FILE.",
			"proxmoxPlanHead":                "Proxmox VE would be installed (dry-run, nothing is changed):",
			"proxmoxRunHead":                 "Installing Proxmox VE:",
			"proxmoxStep.proxmox-repository": "Add the Proxmox repository",
			"proxmoxStep.proxmox-packages":   "Install the Proxmox packages",
			"proxmoxStep.proxmox-storage":    "Set up storage",
			"proxmoxStep.proxmox-network":    "Set up the network (bridge)",
			"proxmoxUnsupported":             "This machine is not supported: %s",
			"proxmoxStepFailed":              "Step %s failed: %v",
			"proxmoxRolledBack":              "The completed steps were rolled back. Fix the cause and run the command again.",
			"proxmoxRollbackWarn":            "Warning: rolling back failed: %v",
			"proxmoxDone":                    "Proxmox VE is installed and registered as host %s.\n",
			"sshConnectFailed":               "Connecting to %s failed: %v. Check the address and run the command again.",
		}
	}
	return messages{
		"command.proxmox install":        "installeer Proxmox VE op deze of een Debian-machine op afstand en registreer die als host",
		"usage.proxmox install":          "app proxmox install (--local | --ssh USER@ADRES --hostkey-fingerprint SHA256:...) [--identity BESTAND] [--dry-run] [--name NAAM] [--adapter fake|real] [--json]",
		"proxmoxArgs":                    "Gebruik --local, of --ssh USER@ADRES samen met --hostkey-fingerprint. Opties: --dry-run, --name NAAM, --identity BESTAND.",
		"proxmoxPlanHead":                "Proxmox VE wordt geïnstalleerd (dry-run, er wordt niets gewijzigd):",
		"proxmoxRunHead":                 "Proxmox VE installeren:",
		"proxmoxStep.proxmox-repository": "Repository van Proxmox toevoegen",
		"proxmoxStep.proxmox-packages":   "Pakketten van Proxmox installeren",
		"proxmoxStep.proxmox-storage":    "Opslag inrichten",
		"proxmoxStep.proxmox-network":    "Netwerk (bridge) instellen",
		"proxmoxUnsupported":             "Deze machine wordt niet ondersteund: %s",
		"proxmoxStepFailed":              "Stap %s is mislukt: %v",
		"proxmoxRolledBack":              "De gelukte stappen zijn teruggedraaid. Los de oorzaak op en voer het commando opnieuw uit.",
		"proxmoxRollbackWarn":            "Waarschuwing: terugdraaien is mislukt: %v",
		"proxmoxDone":                    "Proxmox VE is geïnstalleerd en als host %s geregistreerd.\n",
		"sshConnectFailed":               "Verbinden met %s is mislukt: %v. Controleer het adres en voer het commando opnieuw uit.",
	}
}
