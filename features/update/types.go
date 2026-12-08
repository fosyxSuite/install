package update

// Stapnamen (ook de sleutels in de CLI-teksten).
const (
	StepSnapshot = "snapshot"
	StepUpgrade  = "upgrade"
	StepHealth   = "health"
)

// Statuswaarden van Result.Status.
const (
	StatusUpdated        = "updated"
	StatusUpToDate       = "up_to_date"
	StatusRolledBack     = "rolled_back"
	StatusRollbackFailed = "rollback_failed"
	StatusFailed         = "failed" // fout vóór de wijziging (bv. momentopname mislukt); niets te herstellen
)

// Plan is wat een dry-run toont.
type Plan struct {
	Current  string   `json:"current"`
	Latest   string   `json:"latest"`
	UpToDate bool     `json:"up_to_date"`
	Steps    []string `json:"steps"` // leeg als UpToDate
}

// Result is de uitkomst van Apply.
type Result struct {
	From          string `json:"from"`
	To            string `json:"to"`
	Status        string `json:"status"`
	Healthy       bool   `json:"healthy"`
	Error         string `json:"error,omitempty"`          // oorzaak, nooit geheimen
	RollbackError string `json:"rollback_error,omitempty"` // alleen bij rollback_failed
}
