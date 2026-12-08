package state

import (
	"strings"
	"testing"
)

func TestStatusJSONRunsEmptyHasNoCount(t *testing.T) {
	if got := StatusJSONRuns(nil); got != `{"installaties":[]}` {
		t.Fatalf("got %q", got)
	}
}

func TestStatusJSONRunsListsStepsPerInstallation(t *testing.T) {
	runs := []InstallRun{{ID: 7, Steps: []StepRow{
		{Name: "create-container", Status: StatusRolledBack},
		{Name: "database", Status: StatusFailed},
	}}}
	got := StatusJSONRuns(runs)
	for _, want := range []string{`"id":7`, `"naam":"create-container"`, `"status":"rolled_back"`,
		`"status_tekst":"teruggedraaid"`, `"status":"failed"`, `"status_tekst":"mislukt"`} {
		if !strings.Contains(got, want) {
			t.Errorf("mist %s in %s", want, got)
		}
	}
	if strings.Contains(got, `"aantal"`) {
		t.Errorf("aantal hoort niet top-level: %s", got)
	}
}
