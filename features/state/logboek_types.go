package state

import "time"

// Niveaus van een logregel.
const (
	LogInfo  = "info"
	LogError = "error"
)

// LogLine is één regel in tabel logregels.
type LogLine struct {
	ID        int64
	InstallID int64
	At        time.Time // tijdstip (UTC); bij Append gezet uit de klok van de repository
	Level     string    // LogInfo of LogError
	Step      string    // stapnaam
	Message   string    // altijd gemaskeerd opgeslagen
}
