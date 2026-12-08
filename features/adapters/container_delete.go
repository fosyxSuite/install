package adapters

import (
	"context"
	"fmt"
)

// DeleteContainer verwijdert de container met deze naam uit de nephost.
// Het scenario-falen van StepDelete geeft een fout; onbekend geeft ErrContainerNotFound.
// De aanroep komt altijd in Calls, ook als hij mislukt.
func (f *FakeProxmox) DeleteContainer(ctx context.Context, name string) error {
	f.recordName("delete-container", name)
	if err := f.sc.FailureFor(StepDelete); err != nil {
		return err
	}
	s := f.containerStore()
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[name]; !ok {
		return fmt.Errorf("%w: %s", ErrContainerNotFound, name)
	}
	delete(s.items, name)
	return nil
}

func (p *RealProxmox) DeleteContainer(ctx context.Context, name string) error {
	return errRealContainerTODO
}
