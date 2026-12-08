package installer

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"fosyxinstaller/features/state"
	"fosyxinstaller/platform"
)

const testToken = "tok-9f8e7d6c"

// runLogged draait nepstappen (ok, dan een mislukkende met token in de fout) en
// geeft per stap de regels uit logregels als "stap|niveau|bericht".
func runLogged(t *testing.T, failMsg string, undoErr error) (lines []string, raw string) {
	t.Helper()
	db, err := platform.OpenDB(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := platform.Migrate(db); err != nil {
		t.Fatal(err)
	}
	repo := state.NewLogRepository(db, func() time.Time { return time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC) })
	ctx := context.Background()
	sink := func(step, level, msg string) {
		if err := repo.Append(ctx, state.LogLine{InstallID: 1, Step: step, Level: level, Message: msg}, []string{testToken}); err != nil {
			t.Fatal(err)
		}
	}
	steps := []Step{
		{Name: "een", Run: func(context.Context) (Created, error) { return Created{Made: true}, nil },
			Undo: func(context.Context, Created) error { return nil }},
		{Name: "twee", Run: func(context.Context) (Created, error) { return Created{Made: true}, errors.New(failMsg) },
			Undo: func(context.Context, Created) error { return undoErr }},
	}
	res, _ := Resume(ctx, steps, Options{OnStart: LogStarts(sink, nil), Now: time.Now,
		Prior: nil})
	LogResult(sink, res)
	got, err := repo.List(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range got {
		lines = append(lines, l.Step+"|"+l.Level+"|"+l.Message)
	}
	return lines, strings.Join(lines, "\n")
}

func hasLine(lines []string, prefix string) bool {
	for _, l := range lines {
		if strings.HasPrefix(l, prefix) {
			return true
		}
	}
	return false
}

func TestLogHasLinesPerStep(t *testing.T) {
	lines, _ := runLogged(t, "boem", nil)
	for _, want := range []string{"een|info|start", "een|info|gelukt", "twee|info|start"} {
		if !hasLine(lines, want) {
			t.Fatalf("mist %q in %v", want, lines)
		}
	}
}

func TestLogFailureAndRollbackLines(t *testing.T) {
	lines, _ := runLogged(t, "boem", nil)
	if !hasLine(lines, "twee|error|mislukt: boem") {
		t.Fatalf("foutregel mist: %v", lines)
	}
	if !hasLine(lines, "twee|info|teruggedraaid") {
		t.Fatalf("terugdraairegel mist: %v", lines)
	}
}

func TestLogRollbackFailureLine(t *testing.T) {
	lines, _ := runLogged(t, "boem", errors.New("undo stuk"))
	if !hasLine(lines, "twee|error|terugdraaien mislukt: undo stuk") {
		t.Fatalf("got %v", lines)
	}
}

func TestLogNeverContainsTokenFromError(t *testing.T) {
	_, raw := runLogged(t, "api weigert token="+testToken+" en "+testToken, nil)
	if strings.Contains(raw, testToken) {
		t.Fatalf("token lekt in logregels: %s", raw)
	}
	if !strings.Contains(raw, "***") {
		t.Fatalf("geen masker: %s", raw)
	}
}
