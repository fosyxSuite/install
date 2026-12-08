package cli

// trustMessages geeft de teksten van `host trust`.
func trustMessages(lang string) messages {
	if lang == "en" {
		return messages{
			"command.host trust": "trust the SSH host key of a host",
			"usage.host trust":   "app host trust NAME [--address ADDRESS] [--hostkey-fingerprint SHA256:...]",
			"trustArgs":          "Give exactly one host name; optional: --address and --hostkey-fingerprint.",
			"trustNeedsFlag":     "No terminal available to confirm. Pass --hostkey-fingerprint SHA256:... to trust the key non-interactively.",
			"trustBadFlag":       "The value of --hostkey-fingerprint is not a valid SHA256 fingerprint.",
			"trustStore":         "Storing the host key failed:",
			"trustChanged":       "WARNING: the host key of %s has CHANGED. Stored: %s, now presented: %s. It is not trusted; check whether the host was reinstalled or someone is intercepting the connection.",
			"trustMismatch":      "The fingerprint you gave for %s (%s) does not match the key the host presents (%s). Nothing was saved.",
			"trustShow":          "Host %s presents the key %s.",
			"trustAsk":           "Do you trust this key? (yes/no)",
			"trustDeclined":      "The host key was not trusted; nothing was saved.",
			"trustSaved":         "Host key of %s trusted: %s",
		}
	}
	return messages{
		"command.host trust": "vertrouw de SSH-hostsleutel van een host",
		"usage.host trust":   "app host trust NAAM [--address ADRES] [--hostkey-fingerprint SHA256:...]",
		"trustArgs":          "Geef precies één hostnaam; optioneel: --address en --hostkey-fingerprint.",
		"trustNeedsFlag":     "Geen terminal beschikbaar om te bevestigen. Geef --hostkey-fingerprint SHA256:... mee om de sleutel zonder vraag te vertrouwen.",
		"trustBadFlag":       "De waarde van --hostkey-fingerprint is geen geldige SHA256-vingerafdruk.",
		"trustStore":         "Het opslaan van de hostsleutel is mislukt:",
		"trustChanged":       "WAARSCHUWING: de hostsleutel van %s is GEWIJZIGD. Bewaard: %s, nu getoond: %s. Niet vertrouwd; controleer of de host opnieuw is geïnstalleerd of dat iemand de verbinding onderschept.",
		"trustMismatch":      "De opgegeven vingerafdruk voor %s (%s) komt niet overeen met de sleutel die de host toont (%s). Er is niets opgeslagen.",
		"trustShow":          "Host %s toont de sleutel %s.",
		"trustAsk":           "Vertrouwt u deze sleutel? (ja/nee)",
		"trustDeclined":      "De hostsleutel is niet vertrouwd; er is niets opgeslagen.",
		"trustSaved":         "Hostsleutel van %s vertrouwd: %s",
	}
}
