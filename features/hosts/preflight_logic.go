package hosts

import "fmt"

// JudgeAmount beoordeelt een hoeveelheid (cpu, geheugen, schijf).
// name is de controlenaam, unit bv. "kernen", "MB" of "GB", need de drempel, have de meting.
// err != nil: Outcome fout, Message bevat err.Error() (de oorzaak).
// have < need: Outcome fout, Message exact "nodig: <need> <unit>, aanwezig: <have> <unit>"
// (bv. "nodig: 4096 MB, aanwezig: 2048 MB"). Anders Outcome ok met een korte melding
// (bv. "4096 MB beschikbaar").
func JudgeAmount(name, unit string, need, have int, err error) PreflightCheck {
	if err != nil {
		return PreflightCheck{Name: name, Outcome: PreflightError, Message: err.Error()}
	}
	if have < need {
		return PreflightCheck{
			Name:    name,
			Outcome: PreflightError,
			Message: fmt.Sprintf("nodig: %d %s, aanwezig: %d %s", need, unit, have, unit),
		}
	}
	return PreflightCheck{
		Name:    name,
		Outcome: PreflightOK,
		Message: fmt.Sprintf("%d %s beschikbaar", have, unit),
	}
}

// JudgeReach beoordeelt netwerk, dns of internet. err != nil: fout met de oorzaak in Message.
// ok == false zonder err: fout met melding dat het niet bereikbaar is (noem name).
// Anders Outcome ok met korte melding.
func JudgeReach(name string, ok bool, err error) PreflightCheck {
	if err != nil {
		return PreflightCheck{
			Name:    name,
			Outcome: PreflightError,
			Message: fmt.Sprintf("%s: controle mislukt: %v", name, err),
		}
	}
	if !ok {
		return PreflightCheck{
			Name:    name,
			Outcome: PreflightError,
			Message: fmt.Sprintf("%s: niet bereikbaar", name),
		}
	}
	return PreflightCheck{
		Name:    name,
		Outcome: PreflightOK,
		Message: fmt.Sprintf("%s: bereikbaar", name),
	}
}

// JudgeClock beoordeelt het klokverschil (naam PFClock). err != nil: fout met oorzaak.
// Het absolute verschil > MaxClockSkewSec: Outcome waarschuwing, Message noemt het verschil
// in seconden en geeft advies met "synchroniseer de tijd met NTP". Anders ok.
// Een klokverschil is nooit een fout.
func JudgeClock(skewSeconds int, err error) PreflightCheck {
	if err != nil {
		return PreflightCheck{
			Name:    PFClock,
			Outcome: PreflightError,
			Message: "klok kon niet worden gemeten: " + err.Error(),
		}
	}
	diff := skewSeconds
	if diff < 0 {
		diff = -diff
	}
	if diff > MaxClockSkewSec {
		return PreflightCheck{
			Name:    PFClock,
			Outcome: PreflightWarn,
			Message: fmt.Sprintf("klokverschil van %d seconden is groter dan %d seconden; synchroniseer de tijd met NTP", diff, MaxClockSkewSec),
		}
	}
	return PreflightCheck{
		Name:    PFClock,
		Outcome: PreflightOK,
		Message: fmt.Sprintf("klokverschil van %d seconden", diff),
	}
}

// HasError geeft true als minstens één controle Outcome PreflightError heeft.
func HasError(checks []PreflightCheck) bool {
	for _, c := range checks {
		if c.Outcome == PreflightError {
			return true
		}
	}
	return false
}
