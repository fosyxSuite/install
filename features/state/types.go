package state

import "time"

// Stapstatussen in StepRow.Status (kolom stappen.status).
const (
	StatusPending        = "pending"         // nog niet gestart
	StatusRunning        = "running"         // bezig
	StatusDone           = "done"            // voltooid
	StatusFailed         = "failed"          // mislukt
	StatusRolledBack     = "rolled_back"     // teruggedraaid
	StatusRollbackFailed = "rollback_failed" // terugdraaien mislukt
	StatusSkipped        = "skipped"         // overgeslagen
)

// StepRow is één bewaarde installatiestap (tabel stappen).
type StepRow struct {
	Name     string
	Status   string    // een van de Status*-constanten; leeg = afleiden uit Done en Error (zie StepStatus)
	Done     bool      // de stap slaagde en is niet teruggedraaid
	Made     bool      // de installer maakte er iets voor aan dat opgeruimd moet kunnen worden
	VMID     int       // container waar Made over gaat
	Error    string    // laatste foutmelding (al gemaskeerd door de aanroeper), mag leeg zijn
	Started  time.Time // start van de stap (kolom gestart_op); zero = onbekend
	Finished time.Time // einde van de stap (kolom klaar_op); zero = onbekend of nog bezig
}

// InstallRun is één bewaarde installatie (tabel installaties) met zijn stappen
// in uitvoervolgorde.
type InstallRun struct {
	ID      int64  // 0 = nog niet bewaard
	Host    string // adres van de Proxmox-host (uit de configuratie)
	VMID    int    // container van Fosyx Core
	Adapter string // "fake" of "real"
	Config  string // JSON van de installatieconfiguratie (alleen verwijzingen, nooit geheimen)
	State   string // "running", "done", "failed" of "interrupted"
	Steps   []StepRow
}
