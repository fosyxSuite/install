package installer

import "encoding/json"

// Uitkomst vertaalt een Status naar de JSON-uitkomst: done en rolled_back →
// "aangemaakt", already_done en skipped → "overgeslagen", failed en
// rollback_failed → "mislukt".
func Uitkomst(status string) string {
	switch status {
	case StatusDone, StatusRolledBack:
		return "aangemaakt"
	case StatusFailed, StatusRollbackFailed:
		return "mislukt"
	}
	return "overgeslagen"
}

// MarshalJSON voegt "stap" (de stapnaam) en "uitkomst" toe aan de bestaande velden.
func (s StepResult) MarshalJSON() ([]byte, error) {
	type plain StepResult
	return json.Marshal(struct {
		plain
		Stap     string `json:"stap"`
		Uitkomst string `json:"uitkomst"`
	}{plain(s), s.Name, Uitkomst(s.Status)})
}
