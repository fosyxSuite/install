package installer

// ApplyRollback verwerkt de uitkomsten van een terugdraaiactie (undone, bv. van
// UndoPrevious) in een KOPIE van res: per stap met dezelfde naam als een item in undone
// worden Status en RollbackError overgenomen. RolledBack wordt true als undone niet leeg
// is. FailedStep, Err, Interrupted en Error van de stappen blijven ongewijzigd; res zelf
// verandert niet.
func ApplyRollback(res RunResult, undone []StepResult) RunResult {
	steps := make([]StepResult, len(res.Steps))
	copy(steps, res.Steps)
	for _, u := range undone {
		for i := range steps {
			if steps[i].Name == u.Name {
				steps[i].Status = u.Status
				steps[i].RollbackError = u.RollbackError
			}
		}
	}
	res.Steps = steps
	res.RolledBack = res.RolledBack || len(undone) > 0
	return res
}

// ClearRolledBack geeft een KOPIE van priors waarin elke stap die in undone met Status
// StatusRolledBack voorkomt is teruggezet naar Prior{Name} (niet klaar, niets gemaakt).
// Stappen waarvan het terugdraaien mislukte (rollback_failed) en onaangeroerde stappen
// houden hun Prior, zodat `--restart` het opruimen opnieuw kan proberen.
func ClearRolledBack(priors []Prior, undone []StepResult) []Prior {
	out := make([]Prior, len(priors))
	copy(out, priors)
	for i, p := range out {
		for _, u := range undone {
			if u.Name == p.Name && u.Status == StatusRolledBack {
				out[i] = Prior{Name: p.Name}
			}
		}
	}
	return out
}
