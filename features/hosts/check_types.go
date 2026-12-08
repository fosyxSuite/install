package hosts

// Uitkomsten van een controle.
const (
	OutcomePass = "geslaagd"
	OutcomeWarn = "waarschuwing"
	OutcomeFail = "mislukt"
)

// Namen van de controles.
const (
	CheckVersion    = "versie"
	CheckPrivileges = "rechten"
	CheckStorage    = "opslag"
	CheckNetwork    = "netwerk"
)

// Drempels voor vrije opslagruimte (bytes).
const (
	StorageFailBytes int64 = 4 << 30  // onder 4 GiB: mislukt
	StorageWarnBytes int64 = 20 << 30 // onder 20 GiB: waarschuwing
)

// Check is één beoordeelde controle.
type Check struct {
	Name    string `json:"name"`
	Outcome string `json:"outcome"` // OutcomePass, OutcomeWarn of OutcomeFail
	Message string `json:"message"` // leesbare toelichting
	Advice  string `json:"advice"`  // wat de gebruiker kan doen; leeg bij geslaagd
}

// HostReport is het resultaat van CheckHost.
type HostReport struct {
	Checks  []Check `json:"checks"`
	Outcome string  `json:"outcome"` // mislukt als minstens één controle mislukt
}
