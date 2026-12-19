package pvelocal

import (
	"context"
	"fmt"
)

// Namen van de stappen, in uitvoervolgorde.
const (
	StepHosts      = "hosts"
	StepRepository = "repository"
	StepUpgrade    = "upgrade"
	StepKernel     = "kernel"
	StepReboot     = "reboot"
	StepPackages   = "packages"
	StepNetworking = "networking"
	StepCleanup    = "cleanup"
	StepBridge     = "bridge"
)

// Paden en constanten.
const (
	StatePath      = "/var/lib/fosyx-installer/pve-install.json"
	SourcesPath    = "/etc/apt/sources.list.d/proxmox.sources"
	KeyringPath    = "/usr/share/keyrings/proxmox-archive-keyring.gpg"
	KeyringURL     = "https://enterprise.proxmox.com/debian/proxmox-archive-keyring-trixie.gpg"
	KeyringSHA     = "136673be77aba35dcce385b28737689ad64fd785a797e57897589aed08db6e45"
	HostsPath      = "/etc/hosts"
	InterfacesPath = "/etc/network/interfaces"
	UnitName       = "fosyx-installer-resume.service"
	UnitPath       = "/etc/systemd/system/" + UnitName
	ProbeIP        = "1.1.1.1" // alleen voor `ip route get`; er wordt niets naartoe gestuurd
)

// Steps geeft de stappen in volgorde.
func Steps() []string {
	return []string{StepHosts, StepRepository, StepUpgrade, StepKernel, StepReboot,
		StepPackages, StepNetworking, StepCleanup, StepBridge}
}

// Cmd is één uit te voeren commando. Stdin en Env bevatten nooit geheimen.
type Cmd struct {
	Name  string
	Args  []string
	Env   map[string]string
	Stdin string
}

// Sys is de adapter naar de machine. Een ontbrekend bestand geeft een fout waarvoor
// errors.Is(err, os.ErrNotExist) waar is. Run geeft stdout en bij falen een fout
// waarvan de tekst de laatste foutregel van het commando is.
type Sys interface {
	ReadFile(path string) ([]byte, error)
	WriteFile(path string, data []byte, mode uint32) error
	Remove(path string) error
	Run(ctx context.Context, c Cmd) (string, error)
	Download(ctx context.Context, url string) ([]byte, error)
	Reboot(ctx context.Context) error
}

// State is de bewaarde voortgang.
type State struct {
	Done []string `json:"done"`
}

// Options zijn de instellingen voor Run.
type Options struct {
	Exe      string       // pad van het installer-programma, voor de hervat-eenheid
	Progress func(string) // regels voor de gebruiker; mag nil zijn
}

// Outcome is het resultaat van Run zonder fout.
type Outcome struct {
	Rebooting bool // de server herstart; de hervat-eenheid gaat verder
	Done      bool // alle stappen zijn klaar
}

// StepError beschrijft een mislukte stap.
type StepError struct {
	Step string
	Cmd  string // commando met argumenten, zonder geheimen
	Line string // laatste foutregel
}

func (e *StepError) Error() string {
	return fmt.Sprintf("stap %s mislukt: commando '%s': %s", e.Step, e.Cmd, e.Line)
}

// PrimaryNet is de primaire IPv4-netwerkkaart van deze server.
type PrimaryNet struct {
	Iface   string // bv. eth0
	IP      string // bv. 192.168.1.10
	CIDR    string // bv. 192.168.1.10/24
	Gateway string // bv. 192.168.1.1
}
