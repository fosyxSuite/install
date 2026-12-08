package update

import (
	"context"
	"errors"
	"testing"

	"fosyxinstaller/features/adapters"
)

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"1.0.0", "1.1.0", -1},
		{"1.1.0", "1.0.0", 1},
		{"1.0.0", "1.0.0", 0},
		{"v1.2", "1.2.0", 0},
		{"1.10.0", "1.9.0", 1},
		{"2.0.0-rc1", "2.0.0", 0},
		{"x", "0.0.0", 0},
	}
	for _, c := range cases {
		if got := CompareVersions(c.a, c.b); got != c.want {
			t.Errorf("CompareVersions(%q,%q)=%d, wil %d", c.a, c.b, got, c.want)
		}
	}
}

func TestBuildPlan(t *testing.T) {
	p := BuildPlan("1.0.0", "1.1.0")
	if p.UpToDate || len(p.Steps) != 3 || p.Steps[0] != StepSnapshot || p.Steps[1] != StepUpgrade || p.Steps[2] != StepHealth {
		t.Errorf("plan %+v", p)
	}
	p = BuildPlan("1.1.0", "1.1.0")
	if !p.UpToDate || len(p.Steps) != 0 {
		t.Errorf("plan %+v", p)
	}
}

func TestApplyUpdatesAndIsHealthy(t *testing.T) {
	u := adapters.NewFakeCoreUpdater("")
	res := Apply(context.Background(), u)
	if res.Status != StatusUpdated || !res.Healthy || res.From != "1.0.0" || res.To != "1.1.0" || ExitCodeFor(res) != 0 {
		t.Errorf("res %+v", res)
	}
	if v, _ := u.CurrentVersion(context.Background()); v != "1.1.0" {
		t.Errorf("versie %s", v)
	}
}

func TestApplyHealthFailsRestoresPreviousVersion(t *testing.T) {
	u := adapters.NewFakeCoreUpdater("health-faalt")
	res := Apply(context.Background(), u)
	if res.Status != StatusRolledBack || res.Healthy || res.Error == "" || ExitCodeFor(res) != 1 {
		t.Errorf("res %+v", res)
	}
	if v, _ := u.CurrentVersion(context.Background()); v != "1.0.0" {
		t.Errorf("niet teruggedraaid: %s", v)
	}
}

func TestApplyUpToDateChangesNothing(t *testing.T) {
	u := &stubUpdater{cur: "1.1.0", latest: "1.1.0"}
	res := Apply(context.Background(), u)
	if res.Status != StatusUpToDate || ExitCodeFor(res) != 0 || len(u.calls) != 0 {
		t.Errorf("res %+v, calls %v", res, u.calls)
	}
}

func TestApplySnapshotFailureChangesNothing(t *testing.T) {
	u := &stubUpdater{cur: "1.0.0", latest: "1.1.0", snapErr: errors.New("geen ruimte")}
	res := Apply(context.Background(), u)
	if res.Status != StatusFailed || res.Error != "geen ruimte" || len(u.calls) != 1 {
		t.Errorf("res %+v, calls %v", res, u.calls)
	}
}

func TestApplyRollbackFailureIsReportedSeparately(t *testing.T) {
	u := &stubUpdater{cur: "1.0.0", latest: "1.1.0", healthErr: errors.New("niet gezond"), restoreErr: errors.New("restore stuk")}
	res := Apply(context.Background(), u)
	if res.Status != StatusRollbackFailed || res.Error != "niet gezond" || res.RollbackError != "restore stuk" || ExitCodeFor(res) != 1 {
		t.Errorf("res %+v", res)
	}
}

type stubUpdater struct {
	cur, latest                    string
	snapErr, healthErr, restoreErr error
	calls                          []string
}

func (s *stubUpdater) CurrentVersion(context.Context) (string, error) { return s.cur, nil }
func (s *stubUpdater) LatestVersion(context.Context) (string, error)  { return s.latest, nil }
func (s *stubUpdater) Snapshot(context.Context) (string, error) {
	s.calls = append(s.calls, "snapshot")
	return "snap-1.0.0", s.snapErr
}
func (s *stubUpdater) Upgrade(context.Context, string) error {
	s.calls = append(s.calls, "upgrade")
	return nil
}
func (s *stubUpdater) Health(context.Context) error {
	s.calls = append(s.calls, "health")
	return s.healthErr
}
func (s *stubUpdater) Restore(context.Context, string) error {
	s.calls = append(s.calls, "restore")
	return s.restoreErr
}
