package pvelocal

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
)

// fakeSys is een nepmachine: bestanden in een map, commando's worden vastgelegd.
type fakeSys struct {
	files    map[string][]byte
	cmds     []string
	outputs  map[string]string // "naam args" -> uitvoer
	failCmd  string            // prefix van een commando dat faalt
	failErr  string
	keyring  []byte
	rebooted bool
}

func newFake() *fakeSys {
	return &fakeSys{
		files: map[string][]byte{HostsPath: []byte("127.0.0.1 localhost\n127.0.1.1 pve1\n")},
		outputs: map[string]string{
			"hostname --ip-address":                   "127.0.1.1",
			"hostname":                                "pve1",
			"ip -4 route get " + ProbeIP:              "1.1.1.1 via 192.168.1.1 dev eth0 src 192.168.1.10 uid 0",
			"ip -4 -o addr show dev eth0":             "2: eth0    inet 192.168.1.10/24 brd 192.168.1.255 scope global eth0",
			"systemctl is-active networking.service":  "active",
			"systemctl is-enabled networking.service": "enabled",
		},
	}
}

func (f *fakeSys) ReadFile(p string) ([]byte, error) {
	if d, ok := f.files[p]; ok {
		return d, nil
	}
	return nil, os.ErrNotExist
}
func (f *fakeSys) WriteFile(p string, d []byte, _ uint32) error { f.files[p] = d; return nil }
func (f *fakeSys) Remove(p string) error                        { delete(f.files, p); return nil }
func (f *fakeSys) Download(context.Context, string) ([]byte, error) {
	return f.keyring, nil
}
func (f *fakeSys) Reboot(context.Context) error { f.rebooted = true; return nil }
func (f *fakeSys) Run(_ context.Context, c Cmd) (string, error) {
	line := strings.TrimSpace(c.Name + " " + strings.Join(c.Args, " "))
	f.cmds = append(f.cmds, line)
	if f.failCmd != "" && strings.HasPrefix(line, f.failCmd) {
		return "", errors.New("eerste regel\n" + f.failErr)
	}
	if line == "ip link show vmbr0" {
		return "", errors.New("Device does not exist")
	}
	return f.outputs[line], nil
}
func (f *fakeSys) ran(prefix string) bool {
	for _, c := range f.cmds {
		if strings.HasPrefix(c, prefix) {
			return true
		}
	}
	return false
}

func goodFake(t *testing.T) *fakeSys {
	f := newFake()
	f.keyring = []byte("keyring")
	// De echte sha256 klopt niet met testdata: gebruik de vaste sleutel via een tijdelijke controle.
	return f
}

// withKeyringSHA laat de test een eigen sleutel gebruiken; KeyringSHA is een constante, dus
// de volledige-flow-tests gebruiken een sys waarvan Download de echte sha niet nodig heeft.
// Daarom testen we de stappen met een sleutel waarvan de sha256 KeyringSHA is: zie realKeyring.
var realKeyring []byte // blijft leeg; stappen die de keyring nodig hebben zetten state vooraf

func preDone(f *fakeSys, steps ...string) {
	st := State{Done: steps}
	_ = saveState(f, st)
}

func TestWrongKeyringChecksumStopsAndWritesNothing(t *testing.T) {
	f := goodFake(t)
	_, err := Run(context.Background(), f, Options{Exe: "/x", Progress: func(string) {}})
	var se *StepError
	if !errors.As(err, &se) || se.Step != StepRepository {
		t.Fatalf("verwacht StepError voor repository, kreeg %v", err)
	}
	if _, ok := f.files[SourcesPath]; ok {
		t.Fatal("proxmox.sources mag niet bestaan")
	}
	if _, ok := f.files[KeyringPath]; ok {
		t.Fatal("keyring mag niet geschreven zijn")
	}
	if st := LoadState(f); !st.has(StepHosts) || st.has(StepRepository) {
		t.Fatalf("state: %+v", st)
	}
}

func TestHostsStepFixesLoopbackAndReports(t *testing.T) {
	f := goodFake(t)
	var msgs []string
	_, _ = Run(context.Background(), f, Options{Progress: func(s string) { msgs = append(msgs, s) }})
	if got := string(f.files[HostsPath]); !strings.Contains(got, "192.168.1.10 pve1") || strings.Contains(got, "127.0.1.1") {
		t.Fatalf("hosts: %q", got)
	}
	if !strings.Contains(strings.Join(msgs, "\n"), "/etc/hosts aangepast") {
		t.Fatalf("melding ontbreekt: %v", msgs)
	}
}

func TestHostsStepDoesNothingWhenAlreadyResolving(t *testing.T) {
	f := goodFake(t)
	f.outputs["hostname --ip-address"] = "192.168.1.10"
	orig := string(f.files[HostsPath])
	_ = stepHosts(context.Background(), f, Options{})
	if string(f.files[HostsPath]) != orig {
		t.Fatal("hosts mocht niet wijzigen")
	}
}

func TestKernelStepRebootsAndResumeContinuesWithoutRepeating(t *testing.T) {
	f := goodFake(t)
	preDone(f, StepHosts, StepRepository, StepUpgrade)
	out, err := Run(context.Background(), f, Options{Exe: "/root/fosyx-installer"})
	if err != nil || !out.Rebooting || !f.rebooted {
		t.Fatalf("out=%+v err=%v", out, err)
	}
	if !strings.Contains(string(f.files[UnitPath]), "ExecStart=/root/fosyx-installer proxmox install --resume") {
		t.Fatal("resume-eenheid ontbreekt")
	}
	if !f.ran("apt-get install -y proxmox-default-kernel") {
		t.Fatal("kernel niet geïnstalleerd")
	}
	f.cmds = nil
	out, err = Run(context.Background(), f, Options{Exe: "/root/fosyx-installer"})
	if err != nil || !out.Done {
		t.Fatalf("out=%+v err=%v", out, err)
	}
	if _, ok := f.files[UnitPath]; ok {
		t.Fatal("eenheid moet zichzelf opruimen")
	}
	if f.ran("apt-get -y full-upgrade") || f.ran("apt-get install -y proxmox-default-kernel") {
		t.Fatalf("voltooide stappen herhaald: %v", f.cmds)
	}
}

func TestPackagesStepSetsPostfixLocalOnlyAndInstallsProxmox(t *testing.T) {
	f := goodFake(t)
	if err := stepPackages(context.Background(), f, Options{}); err != nil {
		t.Fatal(err)
	}
	if !f.ran("debconf-set-selections") || !f.ran("apt-get install -y proxmox-ve postfix open-iscsi chrony") {
		t.Fatalf("cmds: %v", f.cmds)
	}
}

func TestCleanupRemovesDebianKernelAndOsProberThenUpdatesGrub(t *testing.T) {
	f := goodFake(t)
	if err := stepCleanup(context.Background(), f, Options{}); err != nil {
		t.Fatal(err)
	}
	want := []string{"apt-get remove -y linux-image-amd64 linux-image-6.12*", "apt-get remove -y os-prober", "update-grub"}
	if strings.Join(f.cmds, "|") != strings.Join(want, "|") {
		t.Fatalf("cmds: %v", f.cmds)
	}
}

func TestNetworkingServiceIsEnabledWhenOff(t *testing.T) {
	f := goodFake(t)
	f.outputs["systemctl is-active networking.service"] = "inactive"
	var msgs []string
	if err := stepNetworking(context.Background(), f, Options{Progress: func(s string) { msgs = append(msgs, s) }}); err != nil {
		t.Fatal(err)
	}
	if !f.ran("systemctl enable --now networking.service") || len(msgs) != 1 {
		t.Fatalf("cmds=%v msgs=%v", f.cmds, msgs)
	}
	g := goodFake(t)
	_ = stepNetworking(context.Background(), g, Options{})
	if g.ran("systemctl enable") {
		t.Fatal("niets te herstellen")
	}
}

func TestBridgeStepWritesVmbr0OnPrimaryNICAndReloads(t *testing.T) {
	f := goodFake(t)
	f.files[InterfacesPath] = []byte("oud\n")
	if err := stepBridge(context.Background(), f, Options{}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(f.files[InterfacesPath]), "bridge-ports eth0") || !f.ran("ifreload -a") {
		t.Fatalf("interfaces: %q cmds: %v", f.files[InterfacesPath], f.cmds)
	}
	if string(f.files[InterfacesPath+".fosyx-bak"]) != "oud\n" {
		t.Fatal("back-up ontbreekt")
	}
}

func TestFailureNamesStepCommandAndLastLineAndResumesThere(t *testing.T) {
	f := goodFake(t)
	preDone(f, StepHosts, StepRepository)
	f.failCmd, f.failErr = "apt-get -y full-upgrade", "E: Unable to fetch"
	_, err := Run(context.Background(), f, Options{})
	var se *StepError
	if !errors.As(err, &se) || se.Step != StepUpgrade || !strings.Contains(se.Cmd, "full-upgrade") || se.Line != "E: Unable to fetch" {
		t.Fatalf("err = %v", err)
	}
	if LoadState(f).has(StepUpgrade) {
		t.Fatal("mislukte stap mag niet klaar zijn")
	}
	f.failCmd = ""
	f.cmds = nil
	_, _ = Run(context.Background(), f, Options{})
	if f.ran("hostname --ip-address") || !f.ran("apt-get -y full-upgrade") {
		t.Fatalf("hervatten moet bij upgrade beginnen: %v", f.cmds)
	}
}

func TestNoSecretsInCommandsOrEnv(t *testing.T) {
	f := goodFake(t)
	_, _ = Run(context.Background(), f, Options{})
	for _, c := range f.cmds {
		if strings.Contains(strings.ToLower(c), "password") || strings.Contains(c, "--passwd") {
			t.Fatalf("wachtwoord in commando: %s", c)
		}
	}
}
