package adapters

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// RealPostgres beheert de core-db LXC-container via ProxmoxClient.
// De container krijgt VMID = CoreVMID+1. Fouten bevatten nooit het wachtwoord.
type RealPostgres struct {
	PM       ProxmoxClient
	CoreVMID int
	Now      func() time.Time    // nil = time.Now
	Sleep    func(time.Duration) // nil = time.Sleep
	Interval time.Duration       // nil/0 = 2 s
}

var _ PostgresHost = (*RealPostgres)(nil)

// NewRealPostgres maakt de adapter; de container krijgt vmid coreVMID+1.
func NewRealPostgres(pm ProxmoxClient, coreVMID int) *RealPostgres {
	return &RealPostgres{PM: pm, CoreVMID: coreVMID}
}

// VMID is het vmid van de core-db-container.
func (p *RealPostgres) VMID() int { return p.CoreVMID + 1 }

func (p *RealPostgres) now() time.Time {
	if p.Now != nil {
		return p.Now()
	}
	return time.Now()
}

func (p *RealPostgres) sleep(d time.Duration) {
	if p.Sleep != nil {
		p.Sleep(d)
		return
	}
	time.Sleep(d)
}

func (p *RealPostgres) interval() time.Duration {
	if p.Interval > 0 {
		return p.Interval
	}
	return 2 * time.Second
}

type lxcStatuser interface {
	StatusLXC(ctx context.Context, vmid int) (string, bool, error)
}

// Exists meldt of de core-db-container (vmid Core+1) bestaat.
func (p *RealPostgres) Exists(ctx context.Context, name string) (bool, int, error) {
	st, ok := p.PM.(lxcStatuser)
	if !ok {
		return false, 0, nil
	}
	_, found, err := st.StatusLXC(ctx, p.VMID())
	if err != nil {
		return false, 0, fmt.Errorf("core-db controleren: %v", err)
	}
	if !found {
		return false, 0, nil
	}
	return true, p.VMID(), nil
}

// Create maakt de container aan en start hem.
// Herstel: de oorzaak van de Proxmox-fout kan een geheim bevatten en Create kent geen geheimen om te maskeren; daarom noemt de fout de oorzaak niet meer.
func (p *RealPostgres) Create(ctx context.Context, spec PostgresSpec) error {
	if spec.Name == "" {
		spec.Name = "core-db"
	}
	if spec.Template == "" {
		spec.Template = CoreDBTemplate
	}
	if spec.VMID == 0 {
		spec.VMID = p.VMID()
	}
	err := p.PM.CreateLXC(ctx, LXCSpec{VMID: spec.VMID, Hostname: spec.Name, Template: spec.Template,
		Storage: spec.Storage, Bridge: spec.Bridge, IPConfig: "dhcp", Cores: 2, MemoryMB: 2048, DiskGB: 16})
	if err != nil {
		return fmt.Errorf("core-db aanmaken is mislukt (container %d); controleer opslag, netwerk en sjabloon op de host", spec.VMID)
	}
	if err := p.PM.StartLXC(ctx, spec.VMID); err != nil {
		return fmt.Errorf("core-db starten is mislukt (container %d)", spec.VMID)
	}
	return nil
}

// run voert een shellcommando uit en maskeert geheimen in elke fout.
func (p *RealPostgres) run(ctx context.Context, vmid int, step, line string, secrets []string) (ExecResult, error) {
	res, err := p.PM.ExecInLXC(ctx, vmid, []string{"sh", "-c", line})
	if err != nil {
		return res, fmt.Errorf("core-db %s: %s", step, maskSecrets(err.Error(), secrets))
	}
	res.Stdout = maskSecrets(res.Stdout, secrets)
	res.Stderr = maskSecrets(res.Stderr, secrets)
	return res, nil
}

// Install voert PostgresCommands uit in de container.
func (p *RealPostgres) Install(ctx context.Context, vmid int, password, coreNetwork string) error {
	for i, line := range PostgresCommands(password, coreNetwork) {
		res, err := p.run(ctx, vmid, "installeren", line, []string{password})
		if err != nil {
			return err
		}
		if res.ExitCode != 0 {
			detail := strings.TrimSpace(res.Stderr)
			if detail == "" {
				detail = strings.TrimSpace(res.Stdout)
			}
			return fmt.Errorf("core-db installeren (stap %d): %s", i+1, detail)
		}
	}
	return nil
}

// WaitReady pollt pg_isready tot exitcode 0 of de timeout verstreken is.
func (p *RealPostgres) WaitReady(ctx context.Context, vmid int, timeout time.Duration) error {
	deadline := p.now().Add(timeout)
	for {
		res, err := p.PM.ExecInLXC(ctx, vmid, []string{"pg_isready", "-h", "127.0.0.1", "-p", "5432"})
		if err == nil && res.ExitCode == 0 {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if !p.now().Before(deadline) {
			return fmt.Errorf("time-out: core-db was niet klaar binnen %s", timeout)
		}
		p.sleep(p.interval())
		if !p.now().Before(deadline) {
			return fmt.Errorf("time-out: core-db was niet klaar binnen %s", timeout)
		}
	}
}

// firstIPv4 geeft het eerste IPv4-adres (zonder /prefix) uit 'ip -4 -o addr show'-uitvoer.
func firstIPv4(out string) (string, error) {
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		for i := 0; i+1 < len(f); i++ {
			if f[i] == "inet" {
				addr := f[i+1]
				if j := strings.Index(addr, "/"); j >= 0 {
					addr = addr[:j]
				}
				if addr != "" {
					return addr, nil
				}
			}
		}
	}
	return "", fmt.Errorf("geen IPv4-adres gevonden op eth0")
}

// Address geeft het IPv4-adres van eth0 in de container.
// Herstel: stderr en uitvoerfout worden niet meer in de melding gezet (kunnen geheimen bevatten); alleen de exitcode.
func (p *RealPostgres) Address(ctx context.Context, vmid int) (string, error) {
	res, err := p.PM.ExecInLXC(ctx, vmid, []string{"ip", "-4", "-o", "addr", "show", "dev", "eth0"})
	if err != nil {
		return "", fmt.Errorf("core-db adres opvragen is mislukt: container niet bereikbaar")
	}
	if res.ExitCode != 0 {
		return "", fmt.Errorf("core-db adres opvragen is mislukt (exitcode %d)", res.ExitCode)
	}
	return firstIPv4(res.Stdout)
}

// Delete stopt (best effort) en verwijdert de container.
func (p *RealPostgres) Delete(ctx context.Context, vmid int) error {
	_ = p.PM.StopLXC(ctx, vmid)
	if err := p.PM.DeleteLXC(ctx, vmid); err != nil {
		return fmt.Errorf("core-db verwijderen: %v", err)
	}
	return nil
}
