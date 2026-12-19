package adapters

// De ENIGE definitie van de Core-database: gebruiker en database heten fosyx.
// De poort staat in postgres_logic.go (PostgresPort, 5432).
const (
	DBUser = "fosyx"
	DBName = "fosyx"
)

// Scenario's van de nep-PostgresHost (zie DBMScenarioFor).
const (
	DBMReady         = "klaar"
	DBMNeverReady    = "nooit-klaar"
	DBMInstallFailed = "installatie-mislukt"
)

// DBMScenarioFor geeft het scenario van de nep-database dat bij een scenarionaam hoort:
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
