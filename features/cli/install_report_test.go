package cli

import (
	"strings"
	"testing"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/installer"
)

func rollbackFailedResult() installer.RunResult {
	return installer.RunResult{
		Err:        adapters.ErrStepFailed,
		FailedStep: "database",
		Steps: []installer.StepResult{
			// Hersteld: de fixture gebruikte de niet-bestaande stapnaam "create"; de echte stap heet "create-container".
			{Name: "create-container", Status: installer.StatusRollbackFailed, RollbackError: "step failed: stap delete: container kon niet worden verwijderd"},
			{Name: "database", Status: "failed", Error: "step failed: stap database: database kon niet worden ingericht"},
		},
	}
}

func TestFailureReportForNamesStepCauseAndNext(t *testing.T) {
	f := failureReportFor(rollbackFailedResult(), 100, "fosyx", installMessages("nl"))
	if f == nil || f.Stap != "database" || f.Oorzaak != "database kon niet worden ingericht" {
		t.Fatalf("fout = %+v", f)
	}
	if !strings.Contains(f.VolgendeStap, "100") || strings.Contains(f.VolgendeStap, "{vmid}") {
		t.Errorf("volgende_stap = %q", f.VolgendeStap)
	}
	if failureReportFor(installer.RunResult{}, 100, "fosyx", installMessages("nl")) != nil {
		t.Error("succes hoort geen fout te geven")
	}
}

func TestRollbackReportForListsManualActions(t *testing.T) {
	w := rollbackReportFor(rollbackFailedResult(), 100, "fosyx", installMessages("nl"))
	if w == nil || len(w.Acties) != 1 || !strings.Contains(w.Acties[0], "verwijder container 100 handmatig") {
		t.Fatalf("waarschuwing = %+v", w)
	}
	if !strings.Contains(w.Kop, "Waarschuwing: terugdraaien mislukt") {
		t.Errorf("kop = %q", w.Kop)
	}
	res := installer.RunResult{Err: adapters.ErrStepFailed, FailedStep: "database"}
	if rollbackReportFor(res, 100, "fosyx", installMessages("nl")) != nil {
		t.Error("geen waarschuwing verwacht als terugdraaien lukte")
	}
}

func TestRedactReports(t *testing.T) {
	redact := func(s string) string { return strings.ReplaceAll(s, "geheim", "***") }
	f := redactFailureReport(&failureReport{Stap: "a", Oorzaak: "geheim", VolgendeStap: "geheim"}, redact)
	if f.Oorzaak != "***" || f.VolgendeStap != "***" {
		t.Errorf("fout = %+v", f)
	}
	w := redactRollbackReport(&rollbackReport{Kop: "k", Acties: []string{"geheim"}}, redact)
	if w.Acties[0] != "***" {
		t.Errorf("waarschuwing = %+v", w)
	}
	if redactFailureReport(nil, redact) != nil || redactRollbackReport(nil, redact) != nil {
		t.Error("nil blijft nil")
	}
}
