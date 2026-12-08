package hosts

// Uitkomsten van een preflight-controle.
const (
	PreflightOK    = "ok"
	PreflightWarn  = "waarschuwing"
	PreflightError = "fout"
)

// Namen van de zeven preflight-controles (in deze volgorde).
const (
	PFCPU      = "cpu"
	PFMemory   = "geheugen"
	PFDisk     = "schijf"
	PFNetwork  = "netwerk"
	PFClock    = "klok"
	PFDNS      = "dns"
	PFInternet = "internet"
)

// Drempels voor Fosyx Core met YugabyteDB.
// AANNAME: deze waarden zijn nog NIET geverifieerd tegen de echte eisen van Core/YugabyteDB.
const (
	MinCPUCores     = 2
	MinMemoryMB     = 4096
	MinDiskFreeGB   = 20
	MaxClockSkewSec = 5 // groter verschil is een waarschuwing
)

// PreflightCheck is één beoordeelde meting.
type PreflightCheck struct {
	Name    string `json:"name"`
	Outcome string `json:"outcome"` // PreflightOK, PreflightWarn of PreflightError
	Message string `json:"message"` // toelichting, bij een meetfout met de oorzaak
}
