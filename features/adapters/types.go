package adapters

import (
	"context"
	"errors"
)

// Foutwaarden van deze feature. De generator maakt ze niet aan, omdat de
// feature geen entiteiten of endpoints heeft; de teksten staan ook in spec.yaml.
var (
	ErrUnknownAdapter  = errors.New("unknown adapter")
	ErrScenarioInvalid = errors.New("invalid scenario")
	ErrUsage           = errors.New("invalid usage")
	ErrVersionTooOld   = errors.New("proxmox version too old")
	ErrStepFailed      = errors.New("step failed")
	ErrHostNotReady    = errors.New("host not ready")
)

// Adaptersoorten en omgevingsvariabelen.
const (
	AdapterFake = "fake"
	AdapterReal = "real"

	EnvAdapter  = "APP_ADAPTER"
	EnvScenario = "APP_SCENARIO"
	EnvToken    = "FOSYX_PVE_TOKEN" // geheim van het API-token (nooit tonen)

	MinProxmoxMajor = 8
)

// Stapnamen waarop een scenario een fout kan simuleren.
const (
	StepVersion     = "version"
	StepPermissions = "permissions"
	StepStorage     = "storage"
	StepBridges     = "bridges"
	StepCreate      = "create"
	StepStart       = "start"
	StepStop        = "stop"
	StepDelete      = "delete"
	StepExec        = "exec"
	StepSSHConnect  = "ssh_connect"
	StepSSHRun      = "ssh_run"
	// StepDatabase faalt bij ExecInLXC met DatabaseCmd als eerste element.
	StepDatabase = "database"
)

// DatabaseCmd is het commando (eerste element van cmd) waarmee de installer
// de database in de container inricht; de fake laat StepDatabase daarop falen.
const DatabaseCmd = "fosyx-database-setup"

// Herstel: Proxmox-installatiestappen zijn geldige fail-sleutels; ParseScenario wees ze anders af.
// AllSteps is de lijst met geldige stapnamen.
var AllSteps = []string{StepVersion, StepPermissions, StepStorage, StepBridges,
	StepCreate, StepStart, StepStop, StepDelete, StepExec, StepSSHConnect, StepSSHRun, StepDatabase,
	StepProxmoxRepository, StepProxmoxPackages, StepProxmoxStorage, StepProxmoxNetwork}

// RequiredPrivileges zijn de rechten die het API-token op pad "/" nodig heeft.
var RequiredPrivileges = []string{"VM.Allocate", "VM.PowerMgmt", "Datastore.AllocateSpace", "Datastore.Audit", "Sys.Audit"}

// Storage is een opslag op de Proxmox-host.
type Storage struct {
	Name      string   `json:"name"`
	Type      string   `json:"type"`
	Content   []string `json:"content"` // bv. rootdir, images, vztmpl
	FreeBytes int64    `json:"free_bytes"`
	Active    bool     `json:"active"`
}

// Bridge is een netwerkbridge op de host.
type Bridge struct {
	Name    string `json:"name"`
	Address string `json:"address"` // CIDR, mag leeg zijn
}

// LXCSpec beschrijft een aan te maken container.
type LXCSpec struct {
	VMID     int    `json:"vmid"`
	Hostname string `json:"hostname"`
	Template string `json:"template"` // bv. local:vztmpl/debian-12.tar.zst
	Storage  string `json:"storage"`
	Bridge   string `json:"bridge"`
	IPConfig string `json:"ip_config"` // "dhcp" of CIDR
	Cores    int    `json:"cores"`
	MemoryMB int    `json:"memory_mb"`
	DiskGB   int    `json:"disk_gb"`
}

// ExecResult is de uitkomst van een uitgevoerd commando.
type ExecResult struct {
	ExitCode int    `json:"exit_code"`
	Stdout   string `json:"stdout"`
	Stderr   string `json:"stderr"`
}

// SSHTarget beschrijft een SSH-verbinding. Fingerprint is de bevestigde
// hostsleutel ("SHA256:..."); zonder Fingerprint weigert Connect.
type SSHTarget struct {
	Addr          string
	User          string
	PrivateKeyPEM []byte
	Fingerprint   string
}

// ProxmoxClient is de adapter naar een Proxmox-host.
type ProxmoxClient interface {
	Version(ctx context.Context) (string, error)       // bv. "8.2.4"
	Permissions(ctx context.Context) ([]string, error) // rechten op pad "/"
	Storages(ctx context.Context) ([]Storage, error)
	Bridges(ctx context.Context) ([]Bridge, error)
	CreateLXC(ctx context.Context, spec LXCSpec) error
	StartLXC(ctx context.Context, vmid int) error
	StopLXC(ctx context.Context, vmid int) error
	DeleteLXC(ctx context.Context, vmid int) error
	ExecInLXC(ctx context.Context, vmid int, cmd []string) (ExecResult, error)
	// StatusLXC geeft de toestand ("running" of "stopped") en of de container bestaat.
	// Een container die niet bestaat is geen fout: ("", false, nil).
	StatusLXC(ctx context.Context, vmid int) (state string, exists bool, err error)
	// SystemInfo geeft de ruwe metingen van de host, zonder oordeel; elke meting
	// heeft een eigen foutveld (zie SystemInfo in system.go).
	SystemInfo(ctx context.Context) (SystemInfo, error)
	// GetContainer geeft de container op naam met instellingen en status; een
	// onbekende naam is geen fout: (leeg, false, nil). Zie container.go.
	GetContainer(ctx context.Context, name string) (ContainerInfo, bool, error)
	// CreateContainer maakt een gestopte container; faalt met een leesbare oorzaak.
	CreateContainer(ctx context.Context, spec ContainerSpec) error
	// StartContainer start de container; daarna meldt GetContainer 'running'.
	StartContainer(ctx context.Context, name string) error
}

// SSHClient is de adapter naar SSH.
type SSHClient interface {
	// Connect verbindt en weigert als de hostsleutel niet gelijk is aan target.Fingerprint.
	Connect(ctx context.Context, target SSHTarget) error
	// HostKeyFingerprint haalt de vingerafdruk op ZONDER de sleutel te vertrouwen.
	HostKeyFingerprint(ctx context.Context, addr string) (string, error)
	Run(ctx context.Context, cmd string) (ExecResult, error)
	Close() error
}

// Scenario stuurt de nep-adapters: afwijkende versie/rechten en fouten per stap.
type Scenario struct {
	Name       string            `json:"name,omitempty"`
	Version    string            `json:"version,omitempty"`    // leeg = standaard 8.2.4
	Privileges []string          `json:"privileges,omitempty"` // nil = alle vereiste rechten
	Fail       map[string]string `json:"fail,omitempty"`       // stapnaam -> foutmelding
	// Storages overschrijft de opslaglijst van de nephost: nil (veld afwezig) = standaardopslag,
	// een lege lijst ({"storages":[]}) = de host heeft geen opslag.
	Storages []Storage `json:"storages,omitempty"`
	// Bridges overschrijft de bridges: nil = vmbr0, lege lijst ({"bridges":[]}) = geen bridge.
	Bridges []Bridge `json:"bridges,omitempty"`
	// HostKey is de SSH-hostsleutel ("SHA256:...") die de nep-SSH toont (zie NewSSH);
	// leeg = FakeFingerprint. Het scenario 'sleutel-gewijzigd' zet hier een andere sleutel.
	HostKey string `json:"host_key,omitempty"`
	// RollbackOnFailure: na een mislukte installatiestap draait `app install` alles terug
	// wat deze run maakte (in omgekeerde volgorde). Standaard (false) blijven geslaagde
	// stappen staan, zodat een volgende run daar kan vervolgen. Gebruikt door het
	// scenario 'terugdraaien-faalt' om het terugdraaien zelf te kunnen laten mislukken.
	RollbackOnFailure bool `json:"rollback_on_failure,omitempty"`
	// System zet de metingen van de nephost (alleen in code/tests); nil = DefaultFakeSystemInfo.
	System *SystemInfo `json:"-"`
}

// GlobalOptions zijn de vlaggen die voor alle commando's gelden.
type GlobalOptions struct {
	Adapter  string
	Scenario string
	JSON     bool
}

// HostCheck is het rapport van `host check`.
type HostCheck struct {
	Host              string    `json:"host"`
	Adapter           string    `json:"adapter"`
	Version           string    `json:"version"`
	VersionOK         bool      `json:"version_ok"`
	MissingPrivileges []string  `json:"missing_privileges"`
	Storages          []Storage `json:"storages"`
	Bridges           []Bridge  `json:"bridges"`
	Problems          []string  `json:"problems"`
	OK                bool      `json:"ok"`
}

// Set bundelt de gekozen adapters.
type Set struct {
	Kind    string
	Proxmox ProxmoxClient
	SSH     SSHClient
}

// RealConfig is de configuratie voor de echte adapters.
type RealConfig struct {
	Address         string // hostnaam, IP of volledige URL
	Node            string // Proxmox-nodenaam, standaard "pve"
	TokenID         string // bv. root@pam!fosyx
	Secret          string // geheim deel van het token
	CertFingerprint string // optioneel: SHA-256 (hex) van het servercertificaat
	// FakeStatePath: alleen voor de nep-adapter. Is het gezet, dan onthoudt de nephost
	// zijn containers in dit JSON-bestand (zie PersistentFake); leeg = alleen geheugen.
	FakeStatePath string
}
