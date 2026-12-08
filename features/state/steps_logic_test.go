package state

import (
	"testing"
	"time"
)

func TestStepStatusAndText(t *testing.T) {
	for _, tc := range []struct {
		row          StepRow
		status, text string
	}{
		{StepRow{Done: true}, "done", "voltooid"},
		{StepRow{Error: "x"}, "failed", "mislukt"},
		{StepRow{}, "pending", "wachtend"},
		{StepRow{Status: "running"}, "running", "bezig"},
		{StepRow{Status: "rolled_back"}, "rolled_back", "teruggedraaid"},
		{StepRow{Status: "rollback_failed", Done: true}, "rollback_failed", "terugdraaien mislukt"},
		{StepRow{Status: "skipped"}, "skipped", "overgeslagen"},
	} {
		got := StepStatus(tc.row)
		if got != tc.status || StepStatusText(got) != tc.text {
			t.Errorf("%+v: %q / %q", tc.row, got, StepStatusText(got))
		}
	}
}

func TestTimestampHelpers(t *testing.T) {
	ts := time.Date(2026, 12, 8, 11, 0, 5, 0, time.FixedZone("x", 3600))
	if got := FormatTS(ts); got != "2026-12-08T10:00:05Z" {
		t.Errorf("FormatTS: %q", got)
	}
	if FormatTS(time.Time{}) != "" || !ParseTS("").IsZero() || !ParseTS("rommel").IsZero() {
		t.Error("leeg of ongeldig moet de nultijd/lege tekst geven")
	}
	if !ParseTS("2026-12-08T10:00:05Z").Equal(ts) {
		t.Error("ParseTS")
	}
	row := StepRow{Started: ts}
	if StepTime(row) != "2026-12-08 10:00:05" {
		t.Errorf("StepTime start: %q", StepTime(row))
	}
	row.Finished = ts.Add(time.Minute)
	if StepTime(row) != "2026-12-08 10:01:05" || StepTime(StepRow{}) != "" {
		t.Errorf("StepTime: %q", StepTime(row))
	}
}

func TestFormatStatusSteps(t *testing.T) {
	steps := []StepRow{
		{Name: "create-container", Status: "rolled_back"},
		{Name: "database", Status: "rollback_failed"},
	}
	want := "1 installatie\n  create-container  teruggedraaid\n  database          terugdraaien mislukt"
	if got := FormatStatusSteps(1, steps); got != want {
		t.Errorf("got %q\nwant %q", got, want)
	}
	if got := FormatStatusSteps(2, nil); got != "2 installaties" {
		t.Errorf("zonder stappen: %q", got)
	}
}

func TestFormatStatusStepsWithTimesAndRunning(t *testing.T) {
	t0 := time.Date(2026, 12, 8, 10, 0, 5, 0, time.UTC)
	steps := []StepRow{
		{Name: "a", Status: "done", Started: t0, Finished: t0.Add(time.Second)},
		{Name: "bbbb", Status: "running", Started: t0.Add(2 * time.Second)},
		{Name: "c", Status: "pending"},
	}
	want := "1 installatie\n" +
		"  a     voltooid  2026-12-08 10:00:06\n" +
		"  bbbb  bezig     2026-12-08 10:00:07\n" +
		"  c     wachtend"
	if got := FormatStatusSteps(1, steps); got != want {
		t.Errorf("got %q\nwant %q", got, want)
	}
}

func TestStatusJSONSteps(t *testing.T) {
	t0 := time.Date(2026, 12, 8, 10, 0, 5, 0, time.UTC)
	steps := []StepRow{
		{Name: "database", Status: "done", Started: t0, Finished: t0.Add(time.Second)},
		{Name: "core", Status: "running", Started: t0.Add(2 * time.Second)},
		{Name: "x", Status: "rolled_back"},
	}
	want := `{"aantal":1,"stappen":[` +
		`{"naam":"database","status":"done","status_tekst":"voltooid","started":"2026-12-08T10:00:05Z","finished":"2026-12-08T10:00:06Z"},` +
		`{"naam":"core","status":"running","status_tekst":"bezig","started":"2026-12-08T10:00:07Z","finished":""},` +
		`{"naam":"x","status":"rolled_back","status_tekst":"teruggedraaid","started":"","finished":""}]}`
	if got := StatusJSONSteps(1, steps); got != want {
		t.Errorf("got %q\nwant %q", got, want)
	}
	if got := StatusJSONSteps(0, nil); got != `{"installaties":[]}` {
		t.Errorf("leeg: %q", got)
	}
	if got := StatusJSONSteps(3, nil); got != `{"aantal":3}` {
		t.Errorf("zonder stappen: %q", got)
	}
}
