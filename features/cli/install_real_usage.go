package cli

// realUsageText is de melding als --adapter real niet alle verbindingsgegevens heeft.
const realUsageText = "voor --adapter real zijn --address, --token-id en de omgevingsvariabele FOSYX_PVE_TOKEN nodig (of gebruik --adapter fake)"

// realUsageFailure meldt ontbrekende verbindingsgegevens als verkeerd gebruik (exitcode 2).
// Zonder --json staat de melding op stderr; met --json is stdout precies één document
// (status usage_error, melding in "fout" en "error") en blijft stderr leeg.
func (r *installRun) realUsageFailure(text string) int {
	text = r.out.redact.Redact(text)
	if !r.asJSON {
		return r.out.failure(exitUsage, text)
	}
	r.out.json(map[string]any{
		"status": "usage_error",
		"error":  text,
		"fout": map[string]any{
			"code":          "missing_connection_details",
			"oorzaak":       text,
			"volgende_stap": "Geef --address, --token-id en FOSYX_PVE_TOKEN op, of gebruik --adapter fake.",
		},
	})
	return exitUsage
}
