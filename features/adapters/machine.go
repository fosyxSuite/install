package adapters

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// Namen van de stappen van een lokale Proxmox-installatie. Ze zijn ook de sleutels
// in Scenario.Fail (bv. {"proxmox-packages": "apt faalde"}).
const (
	StepProxmoxRepository = "proxmox-repository"
	StepProxmoxPackages   = "proxmox-packages"
	StepProxmoxStorage    = "proxmox-storage"
	StepProxmoxNetwork    = "proxmox-network"
	// ScenarioUnsupportedMachine laat de nep-machine een Ubuntu 22.04 zijn.
	ScenarioUnsupportedMachine = "niet-ondersteund"
)

// ErrUnsupportedMachine wordt omwikkeld door CheckMachineSupported; de tekst is de reden.
var ErrUnsupportedMachine = errors.New("machine niet ondersteund")

// MachineInfo beschrijft de machine waarop de installer draait.
type MachineInfo struct {
	OS               string `json:"os"`      // bv. "debian"
	Version          string `json:"version"` // bv. "12"
	Arch             string `json:"arch"`    // bv. "amd64"
	Root             bool   `json:"root"`
	ProxmoxInstalled bool   `json:"proxmox_installed"`
}

// Machine is de adapter om Proxmox VE op deze machine te installeren.
type Machine interface {
	Detect(ctx context.Context) (MachineInfo, error)
	// Apply voert één stap uit (een van de StepProxmox*-namen); herhalen is veilig.
	Apply(ctx context.Context, step string) error
	// Undo draait één stap terug.
	Undo(ctx context.Context, step string) error
	// CreateToken maakt een API-token voor de installer en geeft id en geheim terug.
	CreateToken(ctx context.Context) (tokenID, secret string, err error)
}

// ProxmoxInstallSteps zijn de stappen in uitvoervolgorde.
func ProxmoxInstallSteps() []string {
	return []string{StepProxmoxRepository, StepProxmoxPackages, StepProxmoxStorage, StepProxmoxNetwork}
}

// NewMachine geeft de nep-machine (AdapterFake) of de echte lokale machine.
func NewMachine(kind string, sc Scenario) Machine {
	if kind == AdapterFake {
		return NewFakeMachine(sc)
	}
	return &RealMachine{}
}

// CheckMachineSupported geeft nil als Proxmox VE hier geïnstalleerd kan worden, anders een fout
// die ErrUnsupportedMachine omwikkelt (errors.Is) en in gewone taal (Nederlands) de reden noemt.
// Regels, in deze volgorde: OS moet "debian" zijn (reden noemt het gevonden OS, bv. "ubuntu 22.04");
// Version "12" of "13"; Arch "amd64"; Root moet true zijn ("root-rechten nodig");
// ProxmoxInstalled true = "Proxmox VE staat al op deze machine; registreer die met 'app host add'".
// Vergelijk OS hoofdletterongevoelig. Gebruik fmt.Errorf("%w: ...", ErrUnsupportedMachine, ...).
// Herstel: de stub panickte; afkeuring volgt deze volgorde en noemt de reden in de fout.
func CheckMachineSupported(info MachineInfo) error {
	if !strings.EqualFold(info.OS, "debian") {
		return fmt.Errorf("%w: %s %s wordt niet ondersteund; Proxmox VE installeert alleen op Debian 12 of 13",
			ErrUnsupportedMachine, info.OS, info.Version)
	}
	if !debianVersionOK(info.Version) {
		return fmt.Errorf("%w: Debian %s wordt niet ondersteund; alleen versie 12 of 13",
			ErrUnsupportedMachine, info.Version)
	}
	if info.Arch != "amd64" {
		return fmt.Errorf("%w: architectuur %s wordt niet ondersteund; alleen amd64",
			ErrUnsupportedMachine, info.Arch)
	}
	if !info.Root {
		return fmt.Errorf("%w: root-rechten nodig", ErrUnsupportedMachine)
	}
	if info.ProxmoxInstalled {
		return fmt.Errorf("%w: Proxmox VE staat al op deze machine; registreer die met 'app host add'",
			ErrUnsupportedMachine)
	}
	return nil
}

// debianVersionOK is Debian 12 of 13, ook als VERSION_ID een puntrelease is (12.11).
func debianVersionOK(v string) bool {
	return v == "12" || v == "13" || strings.HasPrefix(v, "12.") || strings.HasPrefix(v, "13.")
}

// FakeMachine is de nep-machine. Standaard: debian 12, amd64, root, geen Proxmox.
// Scenario.Name == ScenarioUnsupportedMachine: ubuntu 22.04. Scenario.Fail[stap] laat Apply van
// die stap falen. Elke aanroep komt in Calls().
type FakeMachine struct {
	sc    Scenario
	calls []string
}

// NewFakeMachine maakt de nep-machine voor het scenario.
func NewFakeMachine(sc Scenario) *FakeMachine { return &FakeMachine{sc: sc} }

// Calls geeft de aanroepen in volgorde, bv. "detect", "apply proxmox-repository", "undo proxmox-repository", "token".
func (f *FakeMachine) Calls() []string { return append([]string(nil), f.calls...) }

// Detect legt "detect" vast en geeft de MachineInfo van het scenario (zie FakeMachine).
func (f *FakeMachine) Detect(ctx context.Context) (MachineInfo, error) {
	f.calls = append(f.calls, "detect")
	if f.sc.Name == ScenarioUnsupportedMachine {
		return MachineInfo{OS: "ubuntu", Version: "22.04", Arch: "amd64", Root: true}, nil
	}
	return MachineInfo{OS: "debian", Version: "12", Arch: "amd64", Root: true}, nil
}

// Apply legt "apply <stap>" vast, ook bij falen. Faalt als Scenario.FailureFor(stap) een fout geeft
// (geef die fout terug); anders nil.
// Herstel: de stub panickte; de aanroep wordt altijd gelogd, ook als de stap faalt.
func (f *FakeMachine) Apply(ctx context.Context, step string) error {
	f.calls = append(f.calls, "apply "+step)
	if err := ctx.Err(); err != nil {
		return err
	}
	return f.sc.FailureFor(step)
}

// Undo legt "undo <stap>" vast en geeft altijd nil.
// Herstel: de stub panickte; undo logt de stap en slaagt altijd.
func (f *FakeMachine) Undo(ctx context.Context, step string) error {
	_ = ctx
	f.calls = append(f.calls, "undo "+step)
	return nil
}

// CreateToken legt "token" vast en geeft vast id "root@pam!fosyx" en geheim "fake-token-secret".
// Herstel: de stub panickte; de nep geeft een vast token terug en logt "token".
func (f *FakeMachine) CreateToken(ctx context.Context) (string, string, error) {
	f.calls = append(f.calls, "token")
	if err := ctx.Err(); err != nil {
		return "", "", err
	}
	return "root@pam!fosyx", "fake-token-secret", nil
}

// RealMachine voert de installatie echt uit op deze Debian-machine via os/exec.
type RealMachine struct{}

// Detect leest /etc/os-release (ID, VERSION_ID), runtime.GOARCH, os.Geteuid()==0 en of
// /usr/bin/pveversion bestaat.
// Herstel: de stub panickte; Detect leest de machine zonder iets te wijzigen.
func (r *RealMachine) Detect(ctx context.Context) (MachineInfo, error) {
	if err := ctx.Err(); err != nil {
		return MachineInfo{}, err
	}
	id, version, err := readOSRelease("/etc/os-release")
	if err != nil {
		return MachineInfo{}, err
	}
	_, statErr := os.Stat("/usr/bin/pveversion")
	return MachineInfo{
		OS: id, Version: version, Arch: runtime.GOARCH,
		Root: os.Geteuid() == 0, ProxmoxInstalled: statErr == nil,
	}, nil
}

// Apply voert de stap uit volgens de Proxmox-wiki "Install Proxmox VE on Debian 12 Bookworm":
// repository = pve-no-subscription-lijst plus sleutel naar /etc/apt/ (geen netwerkdownload buiten apt);
// packages = apt-get install -y proxmox-ve postfix open-iscsi (DEBIAN_FRONTEND=noninteractive);
// storage = zorg dat opslag 'local' bestaat (pvesm status); network = controleer dat een vmbr-bridge
// bestaat, anders fout met uitleg. Commando-uitvoer nooit in foutmeldingen met geheimen; geef stderr-tekst mee.
// Herstel: de stub panickte; elke stap is herhaalbaar en gebruikt alleen apt, geen wget of curl.
func (r *RealMachine) Apply(ctx context.Context, step string) error {
	switch step {
	case StepProxmoxRepository:
		return applyRepository(ctx)
	case StepProxmoxPackages:
		return applyPackages(ctx)
	case StepProxmoxStorage:
		return ensureLocalStorage(ctx)
	case StepProxmoxNetwork:
		return ensureBridge()
	default:
		return fmt.Errorf("onbekende Proxmox-stap %q", step)
	}
}

// Undo draait de stap terug: repository = lijstbestand verwijderen; packages = apt-get remove -y proxmox-ve;
// storage en network = niets doen (nil).
// Herstel: de stub panickte; alleen repository en packages wijzigen de machine terug.
func (r *RealMachine) Undo(ctx context.Context, step string) error {
	switch step {
	case StepProxmoxRepository:
		return undoRepository()
	case StepProxmoxPackages:
		return runCmd(ctx, map[string]string{"DEBIAN_FRONTEND": "noninteractive"}, "apt-get", "remove", "-y", "proxmox-ve")
	case StepProxmoxStorage, StepProxmoxNetwork:
		return nil
	default:
		return fmt.Errorf("onbekende Proxmox-stap %q", step)
	}
}

// CreateToken maakt via `pveum user token add root@pam fosyx --privsep 0 --output-format json`
// een token en geeft ("root@pam!fosyx", waarde uit het veld "value") terug.
// Herstel: de stub panickte; het geheim komt alleen als retourwaarde terug, nooit in de fouttekst.
func (r *RealMachine) CreateToken(ctx context.Context) (string, string, error) {
	out, err := runCmdOut(ctx, nil, "pveum", "user", "token", "add", "root@pam", "fosyx", "--privsep", "0", "--output-format", "json")
	if err != nil {
		return "", "", err
	}
	secret, err := tokenValue(out)
	if err != nil {
		return "", "", err
	}
	return "root@pam!fosyx", secret, nil
}

const (
	pveListPath = "/etc/apt/sources.list.d/pve-install-repo.list"
	pveKeyPath  = "/etc/apt/trusted.gpg.d/proxmox-archive-keyring.gpg"
	pveKeySrc   = "/usr/share/keyrings/proxmox-archive-keyring.gpg"
)

func readOSRelease(path string) (id, version string, err error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", "", fmt.Errorf("kan %s niet lezen: %v", path, err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.Trim(strings.TrimSpace(v), `"'`)
		switch k {
		case "ID":
			id = v
		case "VERSION_ID":
			version = v
		}
	}
	if id == "" {
		return "", "", fmt.Errorf("geen ID in %s", path)
	}
	return id, version, nil
}

func debianSuite(version string) string {
	if version == "13" || strings.HasPrefix(version, "13.") {
		return "trixie"
	}
	return "bookworm"
}

func applyRepository(ctx context.Context) error {
	info, err := (&RealMachine{}).Detect(ctx)
	if err != nil {
		return err
	}
	suite := debianSuite(info.Version)
	key, err := ensureProxmoxKey(ctx, suite)
	if err != nil {
		return err
	}
	line := fmt.Sprintf("deb [arch=amd64 signed-by=%s] http://download.proxmox.com/debian/pve %s pve-no-subscription\n", key, suite)
	if err := os.WriteFile(pveListPath, []byte(line), 0o644); err != nil {
		return fmt.Errorf("repositorylijst schrijven: %v", err)
	}
	return nil
}

// ensureProxmoxKey zet de sleutel in /etc/apt. Staat hij er al, of in /usr/share/keyrings,
// dan wordt hij alleen gekopieerd. Anders haalt apt het pakket proxmox-archive-keyring op
// (tijdelijk trusted=yes). Geen wget of curl.
func ensureProxmoxKey(ctx context.Context, suite string) (string, error) {
	if _, err := os.Stat(pveKeyPath); err == nil {
		return pveKeyPath, nil
	}
	if err := copyKey(pveKeySrc, pveKeyPath); err == nil {
		return pveKeyPath, nil
	}
	if err := installKeyringViaApt(ctx, suite); err != nil {
		return "", err
	}
	if err := copyKey(pveKeySrc, pveKeyPath); err != nil {
		return "", fmt.Errorf("Proxmox-sleutel niet gevonden na installatie van proxmox-archive-keyring: %v", err)
	}
	return pveKeyPath, nil
}

func copyKey(src, dest string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dest, data, 0o644)
}

func installKeyringViaApt(ctx context.Context, suite string) error {
	line := fmt.Sprintf("deb [arch=amd64 trusted=yes] http://download.proxmox.com/debian/pve %s pve-no-subscription\n", suite)
	if err := os.WriteFile(pveListPath, []byte(line), 0o644); err != nil {
		return fmt.Errorf("repositorylijst schrijven: %v", err)
	}
	if err := runCmd(ctx, nil, "apt-get", "update"); err != nil {
		return err
	}
	return runCmd(ctx, map[string]string{"DEBIAN_FRONTEND": "noninteractive"}, "apt-get", "install", "-y", "proxmox-archive-keyring")
}

func applyPackages(ctx context.Context) error {
	if err := runCmd(ctx, nil, "apt-get", "update"); err != nil {
		return err
	}
	return runCmd(ctx, map[string]string{"DEBIAN_FRONTEND": "noninteractive"},
		"apt-get", "install", "-y", "proxmox-ve", "postfix", "open-iscsi")
}

func ensureLocalStorage(ctx context.Context) error {
	out, err := runCmdOut(ctx, nil, "pvesm", "status")
	if err != nil {
		return err
	}
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) > 0 && fields[0] == "local" {
			return nil
		}
	}
	return fmt.Errorf("opslag 'local' ontbreekt; voeg die toe (pvesm status) voordat je verdergaat")
}

func ensureBridge() error {
	entries, err := os.ReadDir("/sys/class/net")
	if err == nil {
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), "vmbr") {
				return nil
			}
		}
	}
	data, readErr := os.ReadFile("/etc/network/interfaces")
	if readErr == nil && strings.Contains(string(data), "vmbr") {
		return nil
	}
	if err != nil && readErr != nil {
		return fmt.Errorf("netwerk niet te lezen: %v", err)
	}
	return fmt.Errorf("geen vmbr-bridge gevonden; maak een bridge (bv. vmbr0) in /etc/network/interfaces")
}

func undoRepository() error {
	if err := os.Remove(pveListPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("repositorylijst verwijderen: %v", err)
	}
	return nil
}

// tokenValue leest het veld "value". De ruwe uitvoer (het geheim) komt niet in de fout.
func tokenValue(out string) (string, error) {
	i := strings.Index(out, "{")
	j := strings.LastIndex(out, "}")
	if i < 0 || j < i {
		return "", fmt.Errorf("token aanmaken: pveum gaf geen JSON terug")
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(out[i:j+1]), &m); err != nil {
		return "", fmt.Errorf("token aanmaken: pveum-antwoord is geen JSON")
	}
	v, _ := m["value"].(string)
	if v == "" {
		return "", fmt.Errorf("token aanmaken: het veld value ontbreekt")
	}
	return v, nil
}

func runCmd(ctx context.Context, env map[string]string, name string, args ...string) error {
	_, err := runCmdOut(ctx, env, name, args...)
	return err
}

func runCmdOut(ctx context.Context, env map[string]string, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	if len(env) > 0 {
		cmd.Env = mergeEnv(os.Environ(), env)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("%s: %s", name, msg)
	}
	return stdout.String(), nil
}

func mergeEnv(base []string, extra map[string]string) []string {
	out := make([]string, 0, len(base)+len(extra))
	for _, e := range base {
		k, _, ok := strings.Cut(e, "=")
		if ok {
			if _, skip := extra[k]; skip {
				continue
			}
		}
		out = append(out, e)
	}
	for k, v := range extra {
		out = append(out, k+"="+v)
	}
	return out
}
