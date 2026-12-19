package installer

// ReplaceDatabaseStep vervangt de stap met naam StepDatabase door db, op dezelfde plek
// en met de naam StepDatabase. Zonder zo'n stap blijven de stappen ongewijzigd.
// De invoer wordt niet aangepast.
func ReplaceDatabaseStep(steps []Step, db Step) []Step {
	out := append([]Step{}, steps...)
	for i, s := range out {
		if s.Name == StepDatabase {
			db.Name = StepDatabase
			out[i] = db
		}
	}
	return out
}
