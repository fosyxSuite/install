package state

import "fosyxinstaller/platform"

// RedactLogMessage maskeert eerst de bekende geheimen (platform.RedactText) en
// daarna herkenbare patronen zoals token=, password= en privésleutels
// (platform.MaskPatterns). Elke logregel gaat hier doorheen vóór het opslaan.
func RedactLogMessage(msg string, secrets []string) string {
	return platform.MaskPatterns(platform.RedactText(msg, secrets))
}
