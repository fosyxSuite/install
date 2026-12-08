package cli

import (
	"reflect"
	"strings"
	"testing"
)

func TestParsePlanArgs(t *testing.T) {
	got, err := parsePlanArgs([]string{"--host", "pve1", "--dhcp", "--name=fosyx-core", "--config", "p.json"})
	want := planArgs{Values: map[string]string{"host": "pve1", "dhcp": "true", "name": "fosyx-core"}, Config: "p.json"}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, %v", got, err)
	}
	got, err = parsePlanArgs([]string{"--dhcp=false", "--ip", "abc"})
	if err != nil || got.Values["dhcp"] != "false" || got.Values["ip"] != "abc" || len(got.Values) != 2 {
		t.Errorf("got %+v, %v", got, err)
	}
	got, err = parsePlanArgs(nil)
	if err != nil || len(got.Values) != 0 || got.Config != "" {
		t.Errorf("leeg: %+v, %v", got, err)
	}
	for _, bad := range [][]string{{"--onbekend"}, {"extra"}, {"--host"}} {
		if _, err := parsePlanArgs(bad); err == nil {
			t.Errorf("%v: verwachtte een fout", bad)
		}
	}
}

func TestPlanCommandsAreRegisteredWithMessages(t *testing.T) {
	for _, lang := range []string{"nl", "en"} {
		msg := translations(lang)
		for _, name := range []string{"plan", "plan show"} {
			// Hersteld: een commandonaam met een spatie moet als losse woorden naar findCommand.
			cmd, _, ok := findCommand(commands(), strings.Fields(name))
			if !ok || cmd.name != name {
				t.Errorf("%s ontbreekt in de commandotabel", name)
			}
			if msg["command."+name] == "" || msg["usage."+name] == "" {
				t.Errorf("%s/%s: teksten ontbreken", lang, name)
			}
		}
	}
}
