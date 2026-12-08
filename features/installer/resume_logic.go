package installer

// RunState is de waarde die de CLI als toestand van de installatie bewaart.
//   - res.Interrupted → "interrupted" (heeft voorrang, ook als Err gevuld is)
//   - anders res.Err != nil → "failed"
//   - anders "done"
func RunState(res RunResult) string {
	if res.Interrupted {
		return "interrupted"
	}
	if res.Err != nil {
		return "failed"
	}
	return "done"
}

// AllAlreadyDone is true als res minstens één stap heeft en ELKE stap Status
// StatusAlreadyDone heeft (er hoefde niets te gebeuren: de installatie was al klaar).
func AllAlreadyDone(res RunResult) bool {
	if len(res.Steps) == 0 {
		return false
	}
	for _, s := range res.Steps {
		if s.Status != StatusAlreadyDone {
			return false
		}
	}
	return true
}

// RestartRecords kiest welke stappen --restart moet opruimen: voor elke stap in
// `steps` (in stapvolgorde) met een Prior met dezelfde Name en Prior.Created.Made == true
// een Record{Step: stap, Created: prior.Created}. Prior.Done doet er niet toe. Priors
// zonder bijbehorende stap en stappen zonder Prior worden genegeerd. Nooit nil
// teruggeven als er niets is: een lege (of nil) slice is goed.
func RestartRecords(steps []Step, priors []Prior) []Record {
	made := make(map[string]Created)
	for _, p := range priors {
		if !p.Created.Made {
			continue
		}
		if _, ok := made[p.Name]; !ok {
			made[p.Name] = p.Created
		}
	}
	out := make([]Record, 0)
	for _, s := range steps {
		if c, ok := made[s.Name]; ok {
			out = append(out, Record{Step: s, Created: c})
		}
	}
	return out
}
