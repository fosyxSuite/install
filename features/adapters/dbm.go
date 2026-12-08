package adapters

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// DBM is de adapter naar FosyxDBM, dat de YugabyteDB-node installeert.
//
// AANNAME (nog te bevestigen met het echte FosyxDBM):
//   - InstallYugabyte start de installatie van één YugabyteDB single node
//     (community) in de LXC-container spec.Container, met spec.Password als
//     wachtwoord van de databasegebruiker. De aanroep keert terug zodra de
//     installatie is gestart of mislukt; hij wacht niet tot de database klaar is.
//   - Herhaald aanroepen voor dezelfde container is veilig (idempotent).
//   - WaitReady pollt tot de database verbindingen accepteert en geeft nil.
//     Is dat niet gelukt binnen timeout, dan volgt een leesbare fout met het
//     woord "time-out". Een geannuleerde ctx geeft ctx.Err() terug.
//   - Fouten bevatten nooit het wachtwoord.
type DBM interface {
	InstallYugabyte(ctx context.Context, spec DBMSpec) error
	WaitReady(ctx context.Context, timeout time.Duration) error
}

// DBMSpec bevat wat FosyxDBM nodig heeft om de database te installeren.
type DBMSpec struct {
	Container string `json:"container"`
	Password  string `json:"-"`
}

// String toont de spec zonder wachtwoord.
func (s DBMSpec) String() string {
	return fmt.Sprintf("DBMSpec{container=%s, password=***}", s.Container)
}

// GoString zorgt dat ook %#v het wachtwoord niet toont.
func (s DBMSpec) GoString() string { return s.String() }

// Scenario's van de nep-DBM.
const (
	DBMReady         = "klaar"
	DBMNeverReady    = "nooit-klaar"
	DBMInstallFailed = "installatie-mislukt"
)

// FakeDBM is de nepimplementatie van DBM.
type FakeDBM struct {
	scenario string
}

// NewFakeDBM maakt een nep-DBM; een leeg scenario betekent "klaar".
func NewFakeDBM(scenario string) (*FakeDBM, error) {
	switch scenario {
	case "", DBMReady:
		return &FakeDBM{scenario: DBMReady}, nil
	case DBMNeverReady, DBMInstallFailed:
		return &FakeDBM{scenario: scenario}, nil
	}
	return nil, fmt.Errorf("onbekend DBM-scenario %q: kies klaar, nooit-klaar of installatie-mislukt", scenario)
}

// InstallYugabyte geeft een fout in scenario 'installatie-mislukt'.
func (f *FakeDBM) InstallYugabyte(ctx context.Context, spec DBMSpec) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if f.scenario == DBMInstallFailed {
		return fmt.Errorf("installatie van de database in container %q is mislukt", spec.Container)
	}
	return nil
}

// WaitReady wacht in 'nooit-klaar' tot de time-out en geeft dan een leesbare fout.
func (f *FakeDBM) WaitReady(ctx context.Context, timeout time.Duration) error {
	if f.scenario != DBMNeverReady {
		return nil
	}
	t := time.NewTimer(timeout)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return errors.New("time-out: de database was niet klaar binnen " + timeout.String())
	}
}
