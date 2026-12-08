package adapters

// DBMScenarioFor geeft het nep-DBM-scenario dat bij een scenarionaam hoort:
// "dbm-nooit-klaar" → DBMNeverReady, "dbm-installatie-mislukt" → DBMInstallFailed,
// al het andere → DBMReady.
func DBMScenarioFor(name string) string {
	switch name {
	case "dbm-nooit-klaar":
		return DBMNeverReady
	case "dbm-installatie-mislukt":
		return DBMInstallFailed
	}
	return DBMReady
}
