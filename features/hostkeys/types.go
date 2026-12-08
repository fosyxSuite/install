package hostkeys

// Decision is de uitkomst van het vergelijken van de getoonde met de bewaarde sleutel.
type Decision string

const (
	// DecisionAsk: er is nog geen sleutel bewaard; de gebruiker moet bevestigen.
	DecisionAsk Decision = "ask"
	// DecisionKnown: de getoonde sleutel is gelijk aan de bewaarde.
	DecisionKnown Decision = "known"
	// DecisionChanged: er is een andere sleutel bewaard; weigeren.
	DecisionChanged Decision = "changed"
)

const fingerprintPrefix = "SHA256:"
