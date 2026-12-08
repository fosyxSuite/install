package installer

// NeedsUndo zegt of er iets op te ruimen is: alleen wat deze run zelf maakte.
func NeedsUndo(c Created) bool { return c.Made }

// ReverseRecords geeft een NIEUWE slice met de records in omgekeerde volgorde
// (laatste eerst). De invoer blijft ongewijzigd; nil/leeg geeft een lege slice.
func ReverseRecords(recs []Record) []Record {
	out := make([]Record, len(recs))
	for i, r := range recs {
		out[len(recs)-1-i] = r
	}
	return out
}

// BuildResult stelt het RunResult samen (Err blijft nil; Execute zet die).
//   - names: alle stapnamen in uitvoervolgorde; Steps heeft precies één item per naam.
//   - forward: uitkomsten van Run (Status done of failed, Error gevuld bij failed).
//     Een naam zonder forward-item krijgt Status skipped.
//   - rollback: uitkomsten van Undo (Status rolled_back of rollback_failed,
//     RollbackError gevuld bij rollback_failed). Een rollback-item met dezelfde
//     naam overschrijft Status en RollbackError van het forward-item; Error blijft.
//   - FailedStep = naam van het forward-item met Status failed (ook als die daarna
//     rolled_back werd; bepaal dit uit forward), anders "".
//   - RolledBack = len(rollback) > 0.
func BuildResult(names []string, forward, rollback []StepResult) RunResult {
	fwd := make(map[string]StepResult, len(forward))
	failed := ""
	for _, f := range forward {
		if _, ok := fwd[f.Name]; !ok {
			fwd[f.Name] = f
		}
		if f.Status == StatusFailed && failed == "" {
			failed = f.Name
		}
	}

	rb := make(map[string]StepResult, len(rollback))
	for _, r := range rollback {
		rb[r.Name] = r
	}

	steps := make([]StepResult, 0, len(names))
	for _, n := range names {
		s, ok := fwd[n]
		if !ok {
			steps = append(steps, StepResult{Name: n, Status: StatusSkipped})
			continue
		}
		if r, ok := rb[n]; ok {
			s.Status = r.Status
			s.RollbackError = r.RollbackError
		}
		steps = append(steps, s)
	}

	return RunResult{
		Steps:      steps,
		FailedStep: failed,
		RolledBack: len(rollback) > 0,
	}
}
