package cli

import (
	"strconv"
	"strings"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/installer"
)

// failureReport is het JSON-veld "fout": stabiele code, wat mislukte, waarom en wat de gebruiker nu kan doen.
type failureReport struct {
	Code         string `json:"code"` // "interrupted" of "step_<stap>_failed"
	Stap         string `json:"stap"`
	Oorzaak      string `json:"oorzaak"`
	VolgendeStap string `json:"volgende_stap"`
}

// rollbackReport is het JSON-veld "terugdraai_waarschuwing": de kop en de handmatige acties.
type rollbackReport struct {
	Kop    string   `json:"kop"`
	Acties []string `json:"acties"`
}

// expandMessage vult {vmid}, {name} en {step} in een berichttekst in.
func expandMessage(text string, vmid int, name, step string) string {
	return strings.NewReplacer("{vmid}", strconv.Itoa(vmid), "{name}", name, "{step}", step).Replace(text)
}

// failureReportFor bouwt het veld "fout" uit een mislukt (of onderbroken) resultaat.
// Geeft nil als de installatie slaagde.
func failureReportFor(res installer.RunResult, vmid int, name string, msg messages) *failureReport {
	if res.Interrupted {
		return &failureReport{
			Code:         "interrupted",
			Stap:         res.FailedStep,
			Oorzaak:      msg["installInterrupted"],
			VolgendeStap: expandMessage(msg["next.default"], vmid, name, res.FailedStep),
		}
	}
	if res.Err == nil {
		return nil
	}
	failed := res.FailedStep
	cause := ""
	for _, s := range res.Steps {
		if s.Name == failed {
			cause = plainCause(s.Error)
			break
		}
	}
	if cause == "" {
		cause = msg["installUnknownCause"]
	}
	next, ok := msg["next."+failed]
	if !ok {
		next = msg["next.default"]
	}
	return &failureReport{Code: "step_" + failed + "_failed", Stap: failed, Oorzaak: cause, VolgendeStap: expandMessage(next, vmid, name, failed)}
}

// rollbackReportFor bouwt het veld "terugdraai_waarschuwing": per stap die niet terug
// te draaien was één handmatige actie. Geeft nil als het terugdraaien niet mislukte.
func rollbackReportFor(res installer.RunResult, vmid int, name string, msg messages) *rollbackReport {
	var actions []string
	for _, step := range res.Steps {
		if step.Status != installer.StatusRollbackFailed {
			continue
		}
		instruction, ok := msg["warn."+step.Name]
		if !ok {
			instruction = msg["warn.default"]
		}
		actions = append(actions, expandMessage(instruction, vmid, name, step.Name))
	}
	if len(actions) == 0 {
		return nil
	}
	return &rollbackReport{Kop: msg["warnHeading"], Acties: actions}
}

// redactFailureReport maskeert alle teksten van het veld "fout".
func redactFailureReport(f *failureReport, redact func(string) string) *failureReport {
	if f == nil {
		return nil
	}
	return &failureReport{Code: f.Code, Stap: redact(f.Stap), Oorzaak: redact(f.Oorzaak), VolgendeStap: redact(f.VolgendeStap)}
}

// redactRollbackReport maskeert alle teksten van het veld "terugdraai_waarschuwing".
func redactRollbackReport(w *rollbackReport, redact func(string) string) *rollbackReport {
	if w == nil {
		return nil
	}
	return &rollbackReport{Kop: redact(w.Kop), Acties: redactStrings(w.Acties, redact)}
}

// scenarioListHint is de lijst van ingebouwde scenario's, voor meldingen.
func scenarioListHint() string {
	return strings.Join(adapters.ScenarioNames(), ", ")
}
