package cli

import "strings"

// isEnglish is waar als msg de Engelse teksten bevat (zelfde herkenning als containerSummary).
func isEnglish(msg messages) bool {
	return strings.HasPrefix(msg["installDone"], "Fosyx Core is installed")
}

// createdStatusText is de statustekst van een zojuist aangemaakte container (stepStatus.created).
func createdStatusText(msg messages) string {
	if v, ok := msg["stepStatus.created"]; ok {
		return v
	}
	if isEnglish(msg) {
		return "created"
	}
	return "aangemaakt"
}

// installDoneNamedText is de slotregel-sjabloon (installDoneNamed) met één %s voor de containernaam.
func installDoneNamedText(msg messages) string {
	if v, ok := msg["installDoneNamed"]; ok {
		return v
	}
	if isEnglish(msg) {
		return "Fosyx Core is installed in container %s."
	}
	return "Fosyx Core is geïnstalleerd in container %s."
}
