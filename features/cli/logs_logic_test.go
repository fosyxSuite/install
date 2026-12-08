package cli

import (
	"strings"
	"testing"
	"time"

	"fosyxinstaller/features/state"
)

// Hersteld: de redactor in deze test maskeerde "hunter2" terwijl de regel "SUPERGEHEIM" bevat; hij maskeert nu het geheim dat in de regel staat.
func TestMaskLogItemsMasksAgainAndFormatsTime(t *testing.T) {
	at := time.Date(2026, 12, 8, 9, 5, 3, 0, time.UTC)
	lines := []state.LogLine{{At: at, Level: "error", Step: "database", Message: "mislukt: token=SUPERGEHEIM"}}
	items := maskLogItems(lines, func(s string) string { return strings.ReplaceAll(s, "SUPERGEHEIM", "***") })
	if len(items) != 1 || items[0].Time != "2026-12-08 09:05:03" || items[0].Level != "error" || items[0].Step != "database" {
		t.Fatalf("items: %+v", items)
	}
	if strings.Contains(items[0].Message, "SUPERGEHEIM") {
		t.Errorf("geheim niet gemaskeerd: %q", items[0].Message)
	}
}

func TestMaskLogItemsAppliesRedactor(t *testing.T) {
	lines := []state.LogLine{{Step: "x", Message: "wachtwoord hunter2"}}
	items := maskLogItems(lines, func(s string) string { return strings.ReplaceAll(s, "hunter2", "***") })
	if items[0].Message != "wachtwoord ***" {
		t.Errorf("got %q", items[0].Message)
	}
}

func TestFormatLogItemsOneLinePerItemWithTimeAndStep(t *testing.T) {
	items := []logItem{
		{Time: "2026-12-08 09:00:00", Level: "info", Step: "create-container", Message: "start"},
		{Time: "2026-12-08 09:00:01", Level: "error", Step: "database", Message: "mislukt"},
	}
	got := formatLogItems(items)
	lines := strings.Split(strings.TrimRight(got, "\n"), "\n")
	if len(lines) != 2 || !strings.HasPrefix(lines[0], "2026-12-08 09:00:00  info ") ||
		!strings.Contains(lines[0], "create-container") || !strings.HasSuffix(lines[1], "database          mislukt") {
		t.Errorf("uitvoer:\n%s", got)
	}
}

func TestLogsIsRegisteredWithMessages(t *testing.T) {
	for _, lang := range []string{"nl", "en"} {
		msg := translations(lang)
		for _, key := range []string{"command.logs", "usage.logs", "logsNone", "logsFailed"} {
			if msg[key] == "" {
				t.Errorf("%s: %s ontbreekt", lang, key)
			}
		}
	}
	if _, _, found := findCommand(commands(), []string{"logs"}); !found {
		t.Error("logs staat niet in de commandotabel")
	}
}
