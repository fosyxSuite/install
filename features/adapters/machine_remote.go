package adapters

import (
	"context"
	"fmt"
	"strings"
)

// RemoteMachine voert dezelfde stappen als RealMachine uit, maar op een andere machine via een
// al verbonden SSHClient (ssh.Run). Draait nooit lokale commando's.
type RemoteMachine struct {
	ssh SSHClient
}

// NewRemoteMachine maakt een RemoteMachine rond een verbonden SSH-client.
func NewRemoteMachine(ssh SSHClient) *RemoteMachine {
	return &RemoteMachine{ssh: ssh}
}

// Detect leest /etc/os-release op de afstandsmachine (ssh.Run "cat /etc/os-release") en geeft MachineInfo
// (zie RealMachine.Detect en readOSRelease in machine.go; hergebruik de parser op de tekst).
func (r *RemoteMachine) Detect(ctx context.Context) (MachineInfo, error) {
	if err := ctx.Err(); err != nil {
		return MachineInfo{}, err
	}
	res, err := r.ssh.Run(ctx, "cat /etc/os-release")
	if err != nil {
		return MachineInfo{}, err
	}
	if res.ExitCode != 0 {
		msg := strings.TrimSpace(res.Stderr)
		if msg == "" {
			msg = fmt.Sprintf("exitcode %d", res.ExitCode)
		}
		return MachineInfo{}, fmt.Errorf("kan /etc/os-release op de machine niet lezen: %s", msg)
	}
	id, version, err := parseOSReleaseText(res.Stdout)
	if err != nil {
		return MachineInfo{}, err
	}
	return MachineInfo{OS: id, Version: version}, nil
}

// parseOSReleaseText leest ID en VERSION_ID uit de tekst van een os-release-bestand (zelfde regels als readOSRelease).
func parseOSReleaseText(text string) (id, version string, err error) {
	for _, line := range strings.Split(text, "\n") {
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
		return "", "", fmt.Errorf("geen ID in /etc/os-release van de machine")
	}
	return id, version, nil
}

// Apply voert één stap uit van ProxmoxInstallSteps() via ssh.Run, idempotent (opnieuw draaien na een
// weggevallen verbinding vervolgt). Neem de commando's over uit RealMachine.Apply en de helpers
// in machine.go (repository, pakketten, opslag, bridge); een niet-nul exitcode is een fout met
// de stderr-tekst. Onbekende stap: fout.
func (r *RemoteMachine) Apply(ctx context.Context, step string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	// run voert cmd uit op de afstandsmachine; een niet-nul exitcode wordt een fout met de stderr-tekst.
	run := func(cmd string) (string, error) {
		res, err := r.ssh.Run(ctx, cmd)
		if err != nil {
			return "", err
		}
		if res.ExitCode != 0 {
			msg := strings.TrimSpace(res.Stderr)
			if msg == "" {
				msg = fmt.Sprintf("exitcode %d", res.ExitCode)
			}
			return "", fmt.Errorf("%s", msg)
		}
		return res.Stdout, nil
	}
	const dpkg = "DEBIAN_FRONTEND=noninteractive "
	switch step {
	case StepProxmoxRepository:
		info, err := r.Detect(ctx)
		if err != nil {
			return err
		}
		suite := debianSuite(info.Version)
		// Sleutel: staat hij er al, of in /usr/share/keyrings, dan kopiëren; anders via apt (tijdelijk trusted=yes).
		keyCmd := fmt.Sprintf(
			"test -f %[1]s || cp %[2]s %[1]s 2>/dev/null || { printf '%%s\\n' 'deb [arch=amd64 trusted=yes] http://download.proxmox.com/debian/pve %[3]s pve-no-subscription' > %[4]s && apt-get update && %[5]sapt-get install -y proxmox-archive-keyring && cp %[2]s %[1]s; }",
			pveKeyPath, pveKeySrc, suite, pveListPath, dpkg)
		if _, err := run(keyCmd); err != nil {
			return err
		}
		line := fmt.Sprintf("deb [arch=amd64 signed-by=%s] http://download.proxmox.com/debian/pve %s pve-no-subscription", pveKeyPath, suite)
		_, err = run(fmt.Sprintf("printf '%%s\\n' '%s' > %s", line, pveListPath))
		return err
	case StepProxmoxPackages:
		_, err := run("apt-get update && " + dpkg + "apt-get install -y proxmox-ve postfix open-iscsi")
		return err
	case StepProxmoxStorage:
		out, err := run("pvesm status")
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
	case StepProxmoxNetwork:
		out, err := run("ls /sys/class/net 2>/dev/null; cat /etc/network/interfaces 2>/dev/null; true")
		if err != nil {
			return err
		}
		if strings.Contains(out, "vmbr") {
			return nil
		}
		return fmt.Errorf("geen vmbr-bridge gevonden; maak een bridge (bv. vmbr0) in /etc/network/interfaces")
	default:
		return fmt.Errorf("onbekende Proxmox-stap %q", step)
	}
}

// Undo draait één stap terug via ssh.Run (zie RealMachine.Undo); stappen zonder terugdraaien geven nil.
func (r *RemoteMachine) Undo(ctx context.Context, step string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	// run voert cmd uit op de afstandsmachine; een niet-nul exitcode wordt een fout met de stderr-tekst.
	run := func(cmd string) error {
		res, err := r.ssh.Run(ctx, cmd)
		if err != nil {
			return err
		}
		if res.ExitCode != 0 {
			msg := strings.TrimSpace(res.Stderr)
			if msg == "" {
				msg = fmt.Sprintf("exitcode %d", res.ExitCode)
			}
			return fmt.Errorf("%s", msg)
		}
		return nil
	}
	switch step {
	case StepProxmoxRepository:
		return run("rm -f " + pveListPath)
	case StepProxmoxPackages:
		return run("DEBIAN_FRONTEND=noninteractive apt-get remove -y proxmox-ve")
	case StepProxmoxStorage, StepProxmoxNetwork:
		return nil
	default:
		return fmt.Errorf("onbekende Proxmox-stap %q", step)
	}
}

// CreateToken maakt via ssh.Run een API-token voor Proxmox en geeft (tokenID, secret) terug
// (zie RealMachine.CreateToken en tokenValue in machine.go). Het geheim komt nooit in een foutmelding.
func (r *RemoteMachine) CreateToken(ctx context.Context) (string, string, error) {
	if err := ctx.Err(); err != nil {
		return "", "", err
	}
	res, err := r.ssh.Run(ctx, "pveum user token add root@pam fosyx --privsep 0 --output-format json")
	if err != nil {
		return "", "", err
	}
	if res.ExitCode != 0 {
		msg := strings.TrimSpace(res.Stderr)
		if msg == "" {
			msg = fmt.Sprintf("exitcode %d", res.ExitCode)
		}
		return "", "", fmt.Errorf("token aanmaken: %s", msg)
	}
	secret, err := tokenValue(res.Stdout)
	if err != nil {
		return "", "", err
	}
	return "root@pam!fosyx", secret, nil
}
