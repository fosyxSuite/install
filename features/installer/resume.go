package installer

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// UndoPrevious ruimt op wat een eerdere run maakte (voor --restart): Rollback over
// RestartRecords(steps, priors), dus in omgekeerde stapvolgorde en met de
// idempotente Undo's van de stappen.
func UndoPrevious(ctx context.Context, steps []Step, priors []Prior) []StepResult {
	return Rollback(ctx, RestartRecords(steps, priors))
}

// stepSkippable zegt of een stap kan worden overgeslagen omdat hij al klaar is.
//   - !has, of !p.Done, of rerun (een eerdere stap draaide in deze run opnieuw):
//     (false, nil), ZONDER s.Check aan te roepen.
//   - s.Check == nil: (true, nil).
//   - anders: de uitkomst van s.Check(ctx) (bij een fout (false, err)).
//
// Zo wordt een container die de installer niet zelf maakte (geen Prior) nooit
// overgenomen, en wordt een verdwenen container opnieuw gemaakt.
func stepSkippable(ctx context.Context, s Step, p Prior, has, rerun bool) (bool, error) {
	if !has || !p.Done || rerun {
		return false, nil
	}
	if s.Check == nil {
		return true, nil
	}
	ok, err := s.Check(ctx)
	if err != nil {
		return false, err
	}
	return ok, nil
}

// attemptStep voert s.Run uit en maakt zo nodig alleen deze stap zelf schoon.
//   - Lukt: StepResult{Name, StatusDone}, Prior{Name, Done: true, Created: created}, nil rollback, nil fout.
//   - Faalt met err: StepResult{Name, StatusFailed, Error: err.Error()}, Prior.Done false.
//     Is NeedsUndo(created): rb = Rollback(ctx, []Record{{Step: s, Created: created}}) en
//     Prior.Created = Created{} als rb[0].Status == StatusRolledBack, anders created
//     (opruimen mislukte: bewaard zodat --restart het opnieuw probeert).
//     Is er niets op te ruimen: rb nil en Prior.Created = Created{}.
//     De fout wordt als vierde waarde teruggegeven (ongewijzigd).
func attemptStep(ctx context.Context, s Step) (StepResult, Prior, []StepResult, error) {
	created, err := s.Run(ctx)
	if err == nil {
		return StepResult{Name: s.Name, Status: StatusDone},
			Prior{Name: s.Name, Done: true, Created: created},
			nil, nil
	}

	res := StepResult{Name: s.Name, Status: StatusFailed, Error: err.Error()}
	prior := Prior{Name: s.Name, Done: false}

	if !NeedsUndo(created) {
		prior.Created = Created{}
		return res, prior, nil, err
	}

	rb := Rollback(ctx, []Record{{Step: s, Created: created}})
	if len(rb) > 0 && rb[0].Status == StatusRolledBack {
		prior.Created = Created{}
	} else {
		prior.Created = created
	}
	return res, prior, rb, err
}

// stamp geeft now() of de nultijd als now nil is.
func stamp(now func() time.Time) time.Time {
	if now == nil {
		return time.Time{}
	}
	return now()
}

// Resume voert de stappen uit en slaat over wat al klaar is (hervatten). Voltooide
// stappen blijven bij een fout STAAN: alleen de mislukte stap ruimt zijn eigen
// aanmaaksel op (attemptStep). priors komt uit opts.Prior, op stapnaam.
// Per stap, in volgorde (rerun begint false):
//  1. ctx.Err() != nil vóór de stap: stop. De overige stappen blijven skipped,
//     Interrupted = true, Err = fmt.Errorf("onderbroken: %w", ctx.Err()), FailedStep "".
//     Geen OnStep-aanroep.
//  2. stepSkippable(ctx, s, prior, has, rerun) == true: StepResult{Name, StatusAlreadyDone};
//     Prior{Name, Done: true, Created: prior.Created} (met de oude Started/Finished behouden);
//     Run wordt niet aangeroepen.
//     Geeft stepSkippable een fout: StepResult{Name, StatusFailed, Error: err.Error()},
//     het Prior van die stap blijft ongewijzigd, rerun blijft ongewijzigd, stop (zie 4).
//  3. Anders: rerun = true; Started = stamp(opts.Now), Finished = zero, Running = true,
//     opts.OnStart(kopie van de priors) als OnStart != nil; dan attemptStep(ctx, s); het
//     Prior van de stap krijgt Started en Finished = stamp(opts.Now) (Running false);
//     de uitkomsten (en rollback-resultaten) worden verzameld.
//  4. Mislukte stap: stop; res.Err = fmt.Errorf("stap %s mislukt: %w", naam, fout);
//     res.Interrupted = ctx.Err() != nil. Eerder voltooide stappen blijven ongemoeid.
//  5. Na elke stap uit 2 en 3 (ook een mislukte): opts.OnStep(kopie van alle priors) als OnStep != nil.
//
// Het resultaat: BuildResult(namen, forward, rollback) plus Err/Interrupted.
// De teruggegeven priors hebben één item per stap in stapvolgorde; een niet bereikte
// stap houdt zijn oude Prior (of Prior{Name} als die er niet was), maar met Done = false
// als rerun inmiddels true is (die stap moet dan opnieuw draaien).
func Resume(ctx context.Context, steps []Step, opts Options) (RunResult, []Prior) {
	priors := make([]Prior, len(steps))
	names := make([]string, len(steps))
	has := make([]bool, len(steps))
	for i, s := range steps {
		names[i] = s.Name
		priors[i] = Prior{Name: s.Name}
		for _, p := range opts.Prior {
			if p.Name == s.Name {
				priors[i] = p
				has[i] = true
				break
			}
		}
	}

	copyTo := func(f func([]Prior)) {
		if f != nil {
			cp := make([]Prior, len(priors))
			copy(cp, priors)
			f(cp)
		}
	}
	notify := func() { copyTo(opts.OnStep) }

	var forward, rollback []StepResult
	var runErr error
	failed := ""
	interrupted := false
	rerun := false
	stop := len(steps)

	for i, s := range steps {
		if ctx.Err() != nil {
			interrupted = true
			runErr = fmt.Errorf("onderbroken: %w", ctx.Err())
			stop = i
			break
		}

		skip, err := stepSkippable(ctx, s, priors[i], has[i], rerun)
		if err != nil {
			forward = append(forward, StepResult{Name: s.Name, Status: StatusFailed, Error: err.Error()})
			failed = s.Name
			runErr = fmt.Errorf("stap %s mislukt: %w", s.Name, err)
			interrupted = ctx.Err() != nil
			stop = i
			notify()
			break
		}
		if skip {
			forward = append(forward, StepResult{Name: s.Name, Status: StatusAlreadyDone})
			priors[i] = Prior{Name: s.Name, Done: true, Created: priors[i].Created,
				Started: priors[i].Started, Finished: priors[i].Finished}
			notify()
			continue
		}

		rerun = true
		start := stamp(opts.Now)
		priors[i].Started, priors[i].Finished, priors[i].Running = start, time.Time{}, true
		copyTo(opts.OnStart)
		sr, pr, rb, err := attemptStep(ctx, s)
		pr.Started, pr.Finished = start, stamp(opts.Now)
		forward = append(forward, sr)
		rollback = append(rollback, rb...)
		priors[i] = pr
		if err != nil || sr.Status != StatusDone {
			if err == nil {
				err = errors.New(sr.Error)
			}
			failed = s.Name
			runErr = fmt.Errorf("stap %s mislukt: %w", s.Name, err)
			interrupted = ctx.Err() != nil
			stop = i
			notify()
			break
		}
		notify()
	}

	if rerun {
		for j := stop; j < len(priors); j++ {
			priors[j].Done = false
		}
	}

	res := BuildResult(names, forward, rollback)
	res.FailedStep = failed
	res.Interrupted = interrupted
	res.Err = runErr
	return res, priors
}
