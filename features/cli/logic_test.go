package cli

import (
	"slices"
	"strings"
	"testing"
)

func TestPickLanguage(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"", "nl"}, {"nl-NL", "nl"}, {"en", "en"}, {" EN_GB.UTF-8 ", "en"}, {"fr", "nl"},
	} {
		if got := pickLanguage(tc.input); got != tc.want {
			t.Errorf("pickLanguage(%q) = %q, verwacht %q", tc.input, got, tc.want)
		}
	}
}

func TestTranslationsHaveTheSameKeys(t *testing.T) {
	nl, en := translations("nl"), translations("en")
	for key, text := range nl {
		if strings.TrimSpace(text) == "" || strings.TrimSpace(en[key]) == "" {
			t.Errorf("vertaalsleutel %q ontbreekt of is leeg", key)
		}
	}
	for key := range en {
		if _, ok := nl[key]; !ok {
			t.Errorf("vertaalsleutel %q ontbreekt in het Nederlands", key)
		}
	}
	for _, cmd := range commands() {
		for _, prefix := range []string{"command.", "usage."} {
			if nl[prefix+cmd.name] == "" || en[prefix+cmd.name] == "" {
				t.Errorf("vertaalsleutel %q ontbreekt voor %s", prefix+cmd.name, cmd.name)
			}
		}
	}
}

func TestFindCommand(t *testing.T) {
	for _, tc := range []struct {
		args []string
		name string
		tail []string
	}{
		{args: []string{"help"}, name: "help"},
		{args: []string{"--version"}, name: "version"},
		{args: []string{"host", "check", "demo"}, name: "host check", tail: []string{"demo"}},
		{args: []string{"host"}},
		{args: []string{"onbekend"}},
		{},
	} {
		cmd, tail, found := findCommand(commands(), tc.args)
		if found != (tc.name != "") || cmd.name != tc.name || (found && !slices.Equal(tail, tc.tail)) {
			t.Errorf("%v: commando %q, resterend %v, gevonden %v", tc.args, cmd.name, tail, found)
		}
	}
}

func TestHelpListsCommandsAndVersionJSONExample(t *testing.T) {
	for _, tc := range []struct{ lang, heading string }{
		{"nl", "Voorbeelden:"},
		{"en", "Examples:"},
	} {
		t.Run(tc.lang, func(t *testing.T) {
			table := commands()
			text := helpText(table, translations(tc.lang))
			list, examples, found := strings.Cut(text, "\n"+tc.heading+"\n")
			if !found || !slices.Contains(strings.Split(examples, "\n"), "app version --json") {
				t.Fatalf("letterlijk JSON-voorbeeld onder %q ontbreekt:\n%s", tc.heading, text)
			}
			for _, cmd := range table {
				if !strings.Contains(list, "\n  "+cmd.name+"  ") {
					t.Errorf("commando %q ontbreekt in de lijst:\n%s", cmd.name, list)
				}
			}
		})
	}
}

func TestCommandHelpUsesOnlyItsOwnExamples(t *testing.T) {
	msg := translations("nl")
	table := commands()
	for _, cmd := range table {
		t.Run(cmd.name, func(t *testing.T) {
			text := commandHelp(cmd, msg)
			usage, examples, found := strings.Cut(text, "\nVoorbeelden:\n")
			if !found || !strings.Contains(usage, "\nGebruik:\n  "+msg["usage."+cmd.name]+"\n") {
				t.Fatalf("gebruik of voorbeelden ontbreken:\n%s", text)
			}
			if !slices.Equal(strings.Split(strings.TrimSuffix(examples, "\n"), "\n"), cmd.examples) {
				t.Errorf("verkeerde voorbeelden voor %q:\n%s", cmd.name, examples)
			}
		})
	}
}
