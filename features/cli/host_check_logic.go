package cli

import (
	"fosyxinstaller/features/hosts"
	"strings"
	"unicode/utf8"
)

// withHostCheckExamples geeft een kopie van de commandotabel waarin "host check" er twee voorbeelden
// bij krijgt (achteraan): "app host check pve1" en "app --json host check pve1".
func withHostCheckExamples(table []command) []command {
	result := append([]command(nil), table...)
	for i, c := range result {
		if c.name == "host check" {
			c.examples = append(append([]string(nil), c.examples...),
				"app host check pve1", "app --json host check pve1")
			result[i] = c
		}
	}
	return result
}

// formatHostChecks maakt de tabel met kolommen msg["hostCheckColCheck"], hostCheckColOutcome en
// hostCheckColNote (Name, Outcome, Message van elke Check, in volgorde), uitgelijnd op de breedste cel
// (breedte in runes; kolommen gescheiden door twee spaties, laatste kolom zonder opvulling), elke regel
// eindigend op "\n". Zonder controles alleen de kopregel. Geeft nooit Advice weer.
func formatHostChecks(checks []hosts.Check, msg messages) string {
	rows := [][]string{{msg["hostCheckColCheck"], msg["hostCheckColOutcome"], msg["hostCheckColNote"]}}
	for _, c := range checks {
		rows = append(rows, []string{c.Name, c.Outcome, c.Message})
	}
	var widths [2]int
	for _, row := range rows {
		for i := 0; i < 2; i++ {
			if n := utf8.RuneCountInString(row[i]); n > widths[i] {
				widths[i] = n
			}
		}
	}
	var b strings.Builder
	for _, row := range rows {
		for i := 0; i < 2; i++ {
			b.WriteString(row[i])
			b.WriteString(strings.Repeat(" ", widths[i]-utf8.RuneCountInString(row[i])+2))
		}
		b.WriteString(row[2])
		b.WriteString("\n")
	}
	return b.String()
}

// hostCheckAdvice geeft voor elke controle met Outcome hosts.OutcomeFail een regel
// "- <Name>: <Advice>\n" (is Advice leeg: "- <Name>: <Message>\n"), voorafgegaan door de regel
// msg["hostCheckAdvice"]+"\n". Geen mislukte controles: lege string. Waarschuwingen tellen niet mee.
func hostCheckAdvice(checks []hosts.Check, msg messages) string {
	var b strings.Builder
	for _, c := range checks {
		if c.Outcome != hosts.OutcomeFail {
			continue
		}
		if b.Len() == 0 {
			b.WriteString(msg["hostCheckAdvice"] + "\n")
		}
		text := c.Advice
		if text == "" {
			text = c.Message
		}
		b.WriteString("- " + c.Name + ": " + text + "\n")
	}
	return b.String()
}
