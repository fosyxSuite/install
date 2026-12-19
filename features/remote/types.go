package remote

import (
	"context"
	"errors"
	"net"
	"strconv"
	"time"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/pvelocal"
)

// DefaultPort is de SSH-poort als de connectiestring geen poort heeft.
const DefaultPort = 22

// ResumeExe is het "programma" in de hervat-eenheid op de doelhost. Bij SSH hervat de installer zelf
// (na het wachten op SSH), dus de eenheid doet niets (/bin/true) en wordt bij de volgende Run opgeruimd.
const ResumeExe = "/bin/true"

// SudoCheckCmd controleert sudo-rechten; het wachtwoord gaat als eerste regel via stdin.
const SudoCheckCmd = "sudo -S -p '' -v"

// ErrConnFormat is de fout bij een ongeldige connectiestring.
var ErrConnFormat = errors.New("gebruik de vorm user@host of user@host:poort")

// Target is een geparste connectiestring.
type Target struct {
	User string
	Host string
	Port int
}

// Addr geeft "host:poort".
func (t Target) Addr() string { return net.JoinHostPort(t.Host, strconv.Itoa(t.Port)) }

// Conn is de SSH-verbinding met wachtwoord. Het wachtwoord komt nooit in een foutmelding.
type Conn interface {
	// HostKeyFingerprint haalt "SHA256:..." op zonder te vertrouwen of in te loggen.
	HostKeyFingerprint(ctx context.Context, addr string) (string, error)
	// Connect logt in met wachtwoord en weigert als de hostsleutel niet gelijk is aan fingerprint.
	Connect(ctx context.Context, addr, user, password, fingerprint string) error
	// RunStdin voert cmd uit met stdin als invoer; een exitcode ongelijk aan 0 is geen fout.
	RunStdin(ctx context.Context, cmd, stdin string) (adapters.ExecResult, error)
	Close() error
}

// Clock maakt wachten testbaar.
type Clock struct {
	Now   func() time.Time
	Sleep func(time.Duration)
}

// InstallParams zijn de invoer van Install.
type InstallParams struct {
	Sys       pvelocal.Sys                    // meestal *RemoteSys
	Reconnect func(ctx context.Context) error // verbindt opnieuw (met bevestigde vingerafdruk)
	Clock     Clock
	FirstWait time.Duration // wachttijd na de herstart-opdracht voordat de eerste poging komt
	Timeout   time.Duration // maximaal wachten op SSH (10 minuten)
	Interval  time.Duration // tijd tussen pogingen
	Progress  func(string)  // regels voor de gebruiker; mag nil zijn
}
