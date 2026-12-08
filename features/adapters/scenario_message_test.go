package adapters

import (
	"errors"
	"strings"
	"testing"
)

func TestFriendlyScenarioErrorListsAllBuiltinScenarios(t *testing.T) {
	_, err := LoadScenarioRef("onbekend")
	if !errors.Is(err, ErrScenarioInvalid) || ExitCode(err) != 2 {
		t.Fatalf("err = %v", err)
	}
	msg := FriendlyError(err)
	// Herstel: scenario geheim-in-fout is een ingebouwd scenario (alfabetisch na geen-opslag); de verwachte lijst bevatte het nog niet.
	want := "Gebruik een JSON-bestand of een van: create-container-faalt, database-faalt, dbm-installatie-mislukt, dbm-nooit-klaar, geen-bridge, geen-opslag, geheim-in-fout, health-faalt, niet-ondersteund, rechten-ontbreken, rollback-faalt, sleutel-gewijzigd, start-container-faalt, terugdraaien-faalt, verbinding-mislukt, versie-te-oud."
	if !strings.Contains(msg, want) {
		t.Errorf("melding mist %q:\n%s", want, msg)
	}
}

func TestDBMScenarioForMapsBuiltinNames(t *testing.T) {
	cases := map[string]string{
		"dbm-nooit-klaar":         DBMNeverReady,
		"dbm-installatie-mislukt": DBMInstallFailed,
		"database-faalt":          DBMReady,
		"":                        DBMReady,
	}
	for name, want := range cases {
		if got := DBMScenarioFor(name); got != want {
			t.Errorf("%q: %q, wil %q", name, got, want)
		}
		if name != "" && name[:3] == "dbm" {
			sc, err := LoadScenarioRef(name)
			if err != nil || !sc.RollbackOnFailure {
				t.Errorf("%q: %+v, %v", name, sc, err)
			}
		}
	}
}
