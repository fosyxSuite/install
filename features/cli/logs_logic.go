package cli

import (
	"fmt"
	"strings"

	"fosyxinstaller/features/state"
)

// logItem is één logregel zoals `app logs` hem toont (en als JSON uitvoert).
type logItem struct {
	Time    string `json:"time"`
	Level   string `json:"level"`
	Step    string `json:"step"`
	Message string `json:"message"`
}

// maskLogItems zet logregels om naar logItems; stap en bericht gaan nog eens door redact.
func maskLogItems(lines []state.LogLine, redact func(string) string) []logItem {
	items := make([]logItem, 0, len(lines))
	for _, l := range lines {
		items = append(items, logItem{
			Time:    l.At.Format("2006-01-02 15:04:05"),
			Level:   l.Level,
			Step:    redact(l.Step),
			Message: redact(l.Message),
		})
	}
	return items
}

// formatLogItems geeft één regel per item: tijd, niveau, stap (16 breed) en bericht.
func formatLogItems(items []logItem) string {
	var b strings.Builder
	for _, it := range items {
		fmt.Fprintf(&b, "%s  %-5s  %-16s  %s\n", it.Time, it.Level, it.Step, it.Message)
	}
	return b.String()
}
