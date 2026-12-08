package adapters

import (
	"context"
	"fmt"
)

// StopContainer zet de container op 'stopped'; onbekend geeft ErrContainerNotFound.
// Het scenario-falen van StepStop geeft een fout. De aanroep komt altijd in Calls
// ("stop-container <naam>"), ook als hij mislukt.
func (f *FakeProxmox) StopContainer(ctx context.Context, name string) error {
	f.recordName("stop-container", name)
	if err := f.sc.FailureFor(StepStop); err != nil {
		return err
	}
	s := f.containerStore()
	s.mu.Lock()
	defer s.mu.Unlock()
	info, ok := s.items[name]
	if !ok {
		return fmt.Errorf("%w: %s", ErrContainerNotFound, name)
	}
	info.Status = ContainerStopped
	s.items[name] = info
	return nil
}

// StopContainer stopt de container en bewaart de nephost.
func (p *PersistentFake) StopContainer(ctx context.Context, name string) error {
	return p.after(p.FakeProxmox.StopContainer(ctx, name))
}

func (p *RealProxmox) StopContainer(ctx context.Context, name string) error {
	return errRealContainerTODO
}
