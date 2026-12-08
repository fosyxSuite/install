package update

import (
	"context"
	"strconv"
	"strings"

	"fosyxinstaller/features/adapters"
)

// CompareVersions vergelijkt twee versies "major.minor.patch" numeriek
// (optioneel met voorloop-"v"; ontbrekende delen tellen als 0; een
// toevoeging na "-" wordt genegeerd). Geeft -1 als a<b, 0 gelijk, 1 als a>b.
// Een onleesbaar deel telt als 0 (geen fout, geen panic).
func CompareVersions(a, b string) int {
	pa := versionParts(a)
	pb := versionParts(b)
	for i := 0; i < 3; i++ {
		if pa[i] < pb[i] {
			return -1
		}
		if pa[i] > pb[i] {
			return 1
		}
	}
	return 0
}

// versionParts zet een versiestring om naar [major, minor, patch].
func versionParts(v string) [3]int {
	var out [3]int
	v = strings.TrimPrefix(v, "v")
	if i := strings.IndexByte(v, '-'); i >= 0 {
		v = v[:i]
	}
	for i, p := range strings.SplitN(v, ".", 3) {
		n, err := strconv.Atoi(p)
		if err == nil && n >= 0 {
			out[i] = n
		}
	}
	return out
}

// BuildPlan maakt het Plan. Is CompareVersions(current, latest) >= 0 dan is
// UpToDate true en Steps leeg; anders Steps = [StepSnapshot, StepUpgrade, StepHealth].
func BuildPlan(current, latest string) Plan {
	if CompareVersions(current, latest) >= 0 {
		return Plan{
			Current:  current,
			Latest:   latest,
			UpToDate: true,
			Steps:    []string{},
		}
	}
	return Plan{
		Current:  current,
		Latest:   latest,
		UpToDate: false,
		Steps:    []string{StepSnapshot, StepUpgrade, StepHealth},
	}
}

// ReadPlan vraagt de huidige en laatste versie aan u en geeft BuildPlan terug.
// Fout van u: teruggeven zonder Plan (leeg Plan).
func ReadPlan(ctx context.Context, u adapters.CoreUpdater) (Plan, error) {
	current, err := u.CurrentVersion(ctx)
	if err != nil {
		return Plan{}, err
	}
	latest, err := u.LatestVersion(ctx)
	if err != nil {
		return Plan{}, err
	}
	return BuildPlan(current, latest), nil
}

// Apply voert de update uit: ReadPlan; is het UpToDate dan Result{Status: StatusUpToDate,
// Healthy: false, From/To = huidige versie} zonder verdere aanroepen. Anders:
// Snapshot (fout → StatusFailed, Error = oorzaak, niets gewijzigd), Upgrade, Health.
// Slagen Upgrade en Health: StatusUpdated, Healthy true, To = laatste versie.
// Faalt Upgrade of Health: Error = de tekst van die fout, dan Restore(snapshot);
// gelukt → StatusRolledBack, mislukt → StatusRollbackFailed met RollbackError.
// Bij terugdraaien is To de laatste (beoogde) versie en Healthy false.
// Gebruik een nieuwe context.WithoutCancel(ctx) voor Restore zodat annuleren
// het terugzetten niet blokkeert. Houd functies kort: splits in hulpfuncties.
func Apply(ctx context.Context, u adapters.CoreUpdater) Result {
	plan, err := ReadPlan(ctx, u)
	if err != nil {
		return Result{Status: StatusFailed, Error: err.Error()}
	}
	if plan.UpToDate {
		return Result{From: plan.Current, To: plan.Current, Status: StatusUpToDate}
	}
	res := Result{From: plan.Current, To: plan.Latest}
	snap, err := u.Snapshot(ctx)
	if err != nil {
		res.Status = StatusFailed
		res.Error = err.Error()
		return res
	}
	if err := u.Upgrade(ctx, plan.Latest); err != nil {
		return restoreAfter(ctx, u, snap, res, err)
	}
	if err := u.Health(ctx); err != nil {
		return restoreAfter(ctx, u, snap, res, err)
	}
	res.Status = StatusUpdated
	res.Healthy = true
	return res
}

// restoreAfter zet de momentopname terug na een mislukte upgrade of gezondheidscontrole.
func restoreAfter(ctx context.Context, u adapters.CoreUpdater, snap string, res Result, cause error) Result {
	res.Error = cause.Error()
	res.Healthy = false
	if err := u.Restore(context.WithoutCancel(ctx), snap); err != nil {
		res.Status = StatusRollbackFailed
		res.RollbackError = err.Error()
		return res
	}
	res.Status = StatusRolledBack
	return res
}

// ExitCodeFor geeft 0 voor StatusUpdated en StatusUpToDate, anders 1.
func ExitCodeFor(res Result) int {
	switch res.Status {
	case StatusUpdated, StatusUpToDate:
		return 0
	default:
		return 1
	}
}
