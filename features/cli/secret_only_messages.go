package cli

// secretOnlyMessages geeft de teksten van `secret set` en `secret list`.
func secretOnlyMessages(lang string) messages {
	if lang == "en" {
		return messages{
			"command.secret set":  "store a secret encrypted (value from stdin, file or environment)",
			"command.secret list": "list the names of stored secrets (never the values)",
			"usage.secret set":    "app secret set NAME (- | --file PATH | --env VARIABLE)",
			"usage.secret list":   "app secret list [--json]",
			"secretArgs":          "Give a name and exactly one source: '-' (stdin), --file PATH or --env VARIABLE. A secret as option value is not allowed.",
			"secretRead":          "Could not read the secret. Check the source; it must not be empty.",
			"secretStore":         "Storing the secret failed:",
			"secretLog":           "Could not open the log file in the data directory.",
			"secretSaved":         "secret stored",
			"secretNone":          "no secrets",
			"secretName":          "NAME",
			"secretCreated":       "CREATED",
		}
	}
	return messages{
		"command.secret set":  "bewaar een geheim versleuteld (waarde via stdin, bestand of omgeving)",
		"command.secret list": "toon de namen van bewaarde geheimen (nooit de waarden)",
		"usage.secret set":    "app secret set NAAM (- | --file PAD | --env VARIABELE)",
		"usage.secret list":   "app secret list [--json]",
		"secretArgs":          "Geef een naam en precies één bron: '-' (stdin), --file PAD of --env VARIABELE. Een geheim als vlagwaarde is niet toegestaan.",
		"secretRead":          "Het geheim lezen is mislukt. Controleer de bron; het mag niet leeg zijn.",
		"secretStore":         "Het geheim opslaan is mislukt:",
		"secretLog":           "Het logboek in de datamap kon niet worden geopend.",
		"secretSaved":         "geheim opgeslagen",
		"secretNone":          "geen geheimen",
		"secretName":          "NAAM",
		"secretCreated":       "AANGEMAAKT",
	}
}
