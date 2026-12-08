package installer

import (
	"context"
	"fmt"
)

// Rollback draait de records terug. Eerst keert hij de volgorde om (ReverseRecords),
// dan roept hij per record Undo(ctx, rec.Created) aan, ook als een eerdere Undo
// faalde. Records met Undo == nil of zonder NeedsUndo worden overgeslagen (geen
// resultaat). Undo draait met context.WithoutCancel(ctx), zodat terugdraaien ook
// werkt als ctx geannuleerd is. Geeft per aangeroepen Undo één StepResult in
// aanroepvolgorde: Status rolled_back, of rollback_failed met RollbackError =
// err.Error().
func Rollback(ctx context.Context, recs []Record) []StepResult {
	var out []StepResult
	undoCtx := context.WithoutCancel(ctx)
	for _, rec := range ReverseRecords(recs) {
		if rec.Step.Undo == nil || !NeedsUndo(rec.Created) {
			continue
		}
		res := StepResult{Name: rec.Step.Name, Status: StatusRolledBack}
		if err := rec.Step.Undo(undoCtx, rec.Created); err != nil {
			res.Status = StatusRollbackFailed
			res.RollbackError = err.Error()
		}
		out = append(out, res)
	}
	return out
}

// Execute voert de stappen in volgorde uit.
//   - Lukt Run: voeg Record{step, created} toe en noteer StepResult{Status: done}.
//   - Faalt Run: noteer StepResult{Status: failed, Error: err.Error()}; is
//     NeedsUndo(created) (de stap maakte al iets), voeg dan ook zijn Record toe
//     (als laatste, dus als eerste om terug te draaien). Stop met uitvoeren; de
//     overige stappen blijven skipped.
//   - Na een fout: Rollback(ctx, records) en BuildResult(namen, forward, rollback).
//   - result.Err = fmt.Errorf("stap %s mislukt: %w", naam, err) (errors.Is werkt
//     op de oorspronkelijke fout). Bij succes: Err nil, RolledBack false.
//
// Een Run die een fout geeft met Created{Made:false} wordt nooit opgeruimd.
func Execute(ctx context.Context, steps []Step) RunResult {
	names := make([]string, 0, len(steps))
	for _, s := range steps {
		names = append(names, s.Name)
	}

	var forward []StepResult
	var records []Record
	var failErr error
	failName := ""

	for _, s := range steps {
		created, err := s.Run(ctx)
		if err == nil {
			records = append(records, Record{Step: s, Created: created})
			forward = append(forward, StepResult{Name: s.Name, Status: StatusDone})
			continue
		}
		forward = append(forward, StepResult{Name: s.Name, Status: StatusFailed, Error: err.Error()})
		if NeedsUndo(created) {
			records = append(records, Record{Step: s, Created: created})
		}
		failErr = err
		failName = s.Name
		break
	}

	if failErr == nil {
		return BuildResult(names, forward, nil)
	}

	// Ruim ook op als ctx al geannuleerd is; Undo moet kunnen draaien.
	rollback := Rollback(context.WithoutCancel(ctx), records)
	res := BuildResult(names, forward, rollback)
	res.Err = fmt.Errorf("stap %s mislukt: %w", failName, failErr)
	return res
}
