package installer

// Niveaus voor LogFunc.
const (
	LogInfo  = "info"
	LogError = "error"
)

// LogFunc ontvangt één logregel. De ontvanger maskeert geheimen (state.RedactLogMessage).
type LogFunc func(step, level, msg string)

// LogStarts wikkelt een OnStart-functie (next mag nil zijn): eerst next, daarna
// per prior met Running = true de regel "start" (niveau info).
func LogStarts(log LogFunc, next func(priors []Prior)) func(priors []Prior) {
	return func(priors []Prior) {
		if next != nil {
			next(priors)
		}
		for _, p := range priors {
			if p.Running {
				log(p.Name, LogInfo, "start")
			}
		}
	}
}

// LogResult logt de uitkomst per stap, in stapvolgorde:
//   - Error gevuld: "mislukt: <Error>" (error)
//   - Status rolled_back: "teruggedraaid" (info)
//   - Status rollback_failed: "terugdraaien mislukt: <RollbackError>" (error)
//   - Status done: "gelukt"; already_done: "al gedaan, overgeslagen" (info)
//   - skipped: niets.
func LogResult(log LogFunc, res RunResult) {
	for _, s := range res.Steps {
		if s.Error != "" {
			log(s.Name, LogError, "mislukt: "+s.Error)
		}
		switch s.Status {
		case StatusRolledBack:
			log(s.Name, LogInfo, "teruggedraaid")
		case StatusRollbackFailed:
			log(s.Name, LogError, "terugdraaien mislukt: "+s.RollbackError)
		case StatusDone:
			log(s.Name, LogInfo, "gelukt")
		case StatusAlreadyDone:
			log(s.Name, LogInfo, "al gedaan, overgeslagen")
		}
	}
}
