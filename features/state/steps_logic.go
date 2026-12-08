package state

import (
	"encoding/json"
	"strings"
	"time"
	"unicode/utf8"
)

// StepStatus geeft de status van een stap: s.Status als die gevuld is, anders
// "done" als Done, anders "failed" als Error != "", anders "pending".
func StepStatus(s StepRow) string {
	switch {
	case s.Status != "":
		return s.Status
	case s.Done:
		return StatusDone
	case s.Error != "":
		return StatusFailed
	}
	return StatusPending
}

// StepStatusText geeft de leesbare Nederlandse tekst bij een status.
func StepStatusText(status string) string {
	switch status {
	case StatusRunning:
		return "bezig"
	case StatusDone:
		return "voltooid"
	case StatusFailed:
		return "mislukt"
	case StatusRolledBack:
		return "teruggedraaid"
	case StatusRollbackFailed:
		return "terugdraaien mislukt"
	case StatusSkipped:
		return "overgeslagen"
	case StatusPending:
		return "wachtend"
	}
	return status
}

// timeLayout is de opmaak van tijden in `app status` (altijd UTC).
const timeLayout = "2006-01-02 15:04:05"

// StepTime geeft de tijd die `app status` per stap toont: Finished als die
// gezet is, anders Started, in UTC met timeLayout; beide leeg: "".
func StepTime(s StepRow) string {
	t := s.Finished
	if t.IsZero() {
		t = s.Started
	}
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(timeLayout)
}

// FormatTS zet een tijd om naar RFC3339 in UTC (voor opslag en --json);
// de nultijd geeft "".
func FormatTS(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

// ParseTS is het omgekeerde van FormatTS: "" of een ongeldige tekst geeft de nultijd.
func ParseTS(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}
	}
	return t
}

// FormatStatusSteps geeft FormatStatus(n) gevolgd door per stap een regel
// (gescheiden door "\n", geen eindregeleinde). Zonder stappen alleen FormatStatus(n).
// Regel: twee spaties, de stapnaam rechts aangevuld met spaties tot de lengte van de
// langste stapnaam, twee spaties en StepStatusText(StepStatus(stap)).
// Heeft MINSTENS ÉÉN stap een StepTime (<> ""), dan wordt die statustekst ook
// rechts aangevuld tot de langste statustekst en volgen twee spaties en StepTime(stap);
// een stap zonder tijd krijgt dan geen tijd en geen overbodige spaties achteraan.
// Heeft geen enkele stap een tijd, dan is de regel precies het oude formaat zonder kolom.
// Lengtes tellen in runes (utf8.RuneCountInString), niet in bytes.
// Voorbeeld zonder tijd: "1 installatie\n  create-container  voltooid\n  database          mislukt"
// Voorbeeld met tijd:   "1 installatie\n  a     voltooid  2026-12-08 10:00:05\n  bbbb  bezig     2026-12-08 10:00:06"
func FormatStatusSteps(n int, steps []StepRow) string {
	head := FormatStatus(n)
	if len(steps) == 0 {
		return head
	}
	nameW, statW := 0, 0
	anyTime := false
	for _, s := range steps {
		if l := utf8.RuneCountInString(s.Name); l > nameW {
			nameW = l
		}
		if l := utf8.RuneCountInString(StepStatusText(StepStatus(s))); l > statW {
			statW = l
		}
		if StepTime(s) != "" {
			anyTime = true
		}
	}
	pad := func(s string, w int) string {
		return s + strings.Repeat(" ", w-utf8.RuneCountInString(s))
	}
	var b strings.Builder
	b.WriteString(head)
	for _, s := range steps {
		st := StepStatusText(StepStatus(s))
		t := StepTime(s)
		b.WriteString("\n  ")
		b.WriteString(pad(s.Name, nameW))
		b.WriteString("  ")
		if !anyTime {
			b.WriteString(st)
			continue
		}
		if t == "" {
			b.WriteString(st)
		} else {
			b.WriteString(pad(st, statW))
			b.WriteString("  ")
			b.WriteString(t)
		}
	}
	return b.String()
}

// StatusJSONSteps geeft compacte JSON (encoding/json, in deze veldvolgorde):
// {"aantal":N,"stappen":[{"naam":"..","status":"<code>","status_tekst":"<tekst>","started":"..","finished":".."}]}
// met code = StepStatus(stap), tekst = StepStatusText(code), started = FormatTS(Started)
// en finished = FormatTS(Finished). started en finished zijn ALTIJD aanwezig (geen
// omitempty) en "" als de tijd onbekend is. Zonder stappen (nil of leeg) precies StatusJSON(n).
func StatusJSONSteps(n int, steps []StepRow) string {
	if len(steps) == 0 {
		return StatusJSON(n)
	}
	type stapJSON struct {
		Naam        string `json:"naam"`
		Status      string `json:"status"`
		StatusTekst string `json:"status_tekst"`
		Started     string `json:"started"`
		Finished    string `json:"finished"`
	}
	type statusJSON struct {
		Aantal  int        `json:"aantal"`
		Stappen []stapJSON `json:"stappen"`
	}
	out := statusJSON{Aantal: n, Stappen: make([]stapJSON, 0, len(steps))}
	for _, s := range steps {
		code := StepStatus(s)
		out.Stappen = append(out.Stappen, stapJSON{
			Naam:        s.Name,
			Status:      code,
			StatusTekst: StepStatusText(code),
			Started:     FormatTS(s.Started),
			Finished:    FormatTS(s.Finished),
		})
	}
	b, err := json.Marshal(out)
	if err != nil {
		return StatusJSON(n)
	}
	return string(b)
}
