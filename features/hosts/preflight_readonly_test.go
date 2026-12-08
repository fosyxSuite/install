package hosts

import (
	"context"
	"testing"

	"fosyxinstaller/features/adapters"
)

// writeCounter telt elke schrijfactie op de nepadapter.
type writeCounter struct {
	*adapters.FakeProxmox
	writes int
}

func (w *writeCounter) CreateLXC(ctx context.Context, s adapters.LXCSpec) error {
	w.writes++
	return w.FakeProxmox.CreateLXC(ctx, s)
}
func (w *writeCounter) StartLXC(ctx context.Context, id int) error {
	w.writes++
	return w.FakeProxmox.StartLXC(ctx, id)
}
func (w *writeCounter) StopLXC(ctx context.Context, id int) error {
	w.writes++
	return w.FakeProxmox.StopLXC(ctx, id)
}
func (w *writeCounter) DeleteLXC(ctx context.Context, id int) error {
	w.writes++
	return w.FakeProxmox.DeleteLXC(ctx, id)
}
func (w *writeCounter) ExecInLXC(ctx context.Context, id int, cmd []string) (adapters.ExecResult, error) {
	w.writes++
	return w.FakeProxmox.ExecInLXC(ctx, id, cmd)
}

func TestPreflightOnlyReadsFromTheAdapter(t *testing.T) {
	w := &writeCounter{FakeProxmox: adapters.NewFakeProxmox(adapters.Scenario{})}
	checks := Preflight(context.Background(), w)
	if len(checks) == 0 {
		t.Fatal("geen controles")
	}
	if w.writes != 0 || len(w.Calls()) != 0 {
		t.Errorf("schrijfacties: %d, calls %v", w.writes, w.Calls())
	}
}
