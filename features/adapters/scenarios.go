package adapters

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

// SecretInErrorScenario is het scenario waarin de databasestap faalt met een foutmelding
// die een geheim bevat. Zo is aantoonbaar dat de redactie het geheim maskeert.
const SecretInErrorScenario = "geheim-in-fout"

// CoreHealthFailsAlias is een alias van CoreHealthFails (naam uit de acceptatiecriteria).
const CoreHealthFailsAlias = "gezondheid-faalt"

// rollbackFailsScenario is het scenario waarin de databasestap faalt en daarna ook het
// verwijderen van de container (stap delete), zodat het terugdraaien zelf mislukt.
func rollbackFailsScenario() Scenario {
	return Scenario{
		Name:              "terugdraaien-faalt",
		RollbackOnFailure: true,
		Fail: map[string]string{
			StepDatabase: "database kon niet worden ingericht",
			StepDelete:   "container kon niet worden verwijderd",
		},
	}
}

// BuiltinScenarios zijn de ingebouwde scenario's op naam. 'rollback-faalt' is een
// alias van 'terugdraaien-faalt'. 'sleutel-gewijzigd' toont een andere SSH-hostsleutel.
// 'geen-bridge' heeft geen netwerkbridge; 'geen-opslag' heeft geen opslag.
// 'database-faalt' laat de databasestap falen en draait daarna alle eerder geslaagde
// stappen terug (dat lukt). 'geheim-in-fout' doet hetzelfde, maar de foutmelding bevat
// 'password=Geheim123!' (bedoeld om de redactie te tonen). 'dbm-nooit-klaar' en
// 'dbm-installatie-mislukt' sturen de
// nep-DBM (zie DBMScenarioFor) en draaien na de fout terug. 'health-faalt' (alias
// 'gezondheid-faalt') laat de gezondheidscontrole van de nep-Core falen (zie
// CoreScenarioFor) en draait terug.
// 'create-container-faalt' en 'start-container-faalt' laten het aanmaken respectievelijk
// starten van de container falen, zonder halve container in de nephost.
// 'niet-ondersteund' maakt de nep-machine een Ubuntu (zie FakeMachine).
func BuiltinScenarios() map[string]Scenario {
	return map[string]Scenario{
		"versie-te-oud":            {Name: "versie-te-oud", Version: "6.4-1"},
		"rechten-ontbreken":        {Name: "rechten-ontbreken", Privileges: []string{"Sys.Audit"}},
		"verbinding-mislukt":       {Name: "verbinding-mislukt", Fail: map[string]string{StepVersion: "verbinding geweigerd"}},
		"database-faalt":           {Name: "database-faalt", RollbackOnFailure: true, Fail: map[string]string{StepDatabase: "database kon niet worden ingericht"}},
		SecretInErrorScenario:      {Name: SecretInErrorScenario, RollbackOnFailure: true, Fail: map[string]string{StepDatabase: "database kon niet worden ingericht met password=Geheim123!"}},
		"terugdraaien-faalt":       rollbackFailsScenario(),
		"rollback-faalt":           rollbackFailsScenario(),
		"sleutel-gewijzigd":        {Name: "sleutel-gewijzigd", HostKey: ChangedFingerprint},
		"geen-bridge":              {Name: "geen-bridge", Bridges: []Bridge{}},
		"geen-opslag":              {Name: "geen-opslag", Storages: []Storage{}},
		"dbm-nooit-klaar":          {Name: "dbm-nooit-klaar", RollbackOnFailure: true},
		"dbm-installatie-mislukt":  {Name: "dbm-installatie-mislukt", RollbackOnFailure: true},
		CoreHealthFails:            {Name: CoreHealthFails, RollbackOnFailure: true},
		CoreHealthFailsAlias:       {Name: CoreHealthFailsAlias, RollbackOnFailure: true},
		"create-container-faalt":   {Name: "create-container-faalt", RollbackOnFailure: true, Fail: map[string]string{StepCreate: "aanmaken van de container is mislukt"}},
		"start-container-faalt":    {Name: "start-container-faalt", RollbackOnFailure: true, Fail: map[string]string{StepStart: "starten van de container is mislukt"}},
		ScenarioUnsupportedMachine: {Name: ScenarioUnsupportedMachine},
	}
}

// ScenarioNames geeft de namen van de ingebouwde scenario's, alfabetisch gesorteerd
// (inclusief aliassen).
func ScenarioNames() []string {
	builtin := BuiltinScenarios()
	names := make([]string, 0, len(builtin))
	for n := range builtin {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// LoadScenarioRef laadt een scenario: leeg = standaard (niets afwijkend);
// een bestaand bestand = JSON-bestand; anders een ingebouwde naam; anders een
// fout die ErrScenarioInvalid omwikkelt en alle ingebouwde namen noemt.
func LoadScenarioRef(ref string) (Scenario, error) {
	if ref == "" {
		return Scenario{}, nil
	}
	if st, err := os.Stat(ref); err == nil && !st.IsDir() {
		data, err := os.ReadFile(ref)
		if err != nil {
			return Scenario{}, fmt.Errorf("%w: kan %s niet lezen: %v", ErrScenarioInvalid, ref, err)
		}
		return ParseScenario(data)
	}
	if sc, ok := BuiltinScenarios()[ref]; ok {
		return sc, nil
	}
	return Scenario{}, fmt.Errorf("%w: scenario %q is geen bestand en geen ingebouwde naam (%s)",
		ErrScenarioInvalid, ref, strings.Join(ScenarioNames(), ", "))
}
