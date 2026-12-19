package remote

import (
	"context"
	"errors"
	"fmt"
	"time"

	"fosyxinstaller/features/pvelocal"
)

// Install installeert Proxmox VE op de doelhost met pvelocal.Run(ctx, p.Sys, pvelocal.Options{Exe: ResumeExe,
// Progress: p.Progress}). Geeft Rebooting terug: sluit niets zelf, maar wacht p.FirstWait (p.Clock.Sleep),
// roep dan WaitForSSH(ctx, p.Reconnect, p.Clock, p.Timeout, p.Interval) aan (fout: geef die terug) en
// roep pvelocal.Run opnieuw aan; de staat op de doelhost zorgt dat voltooide stappen niet herhaald worden.
// Done: nil. Een fout van pvelocal.Run: direct teruggeven. Maximaal 5 rondes, daarna de fout
// "te veel herstarts". Meld de herstart en het wachten via p.Progress (als die niet nil is).
func Install(ctx context.Context, p InstallParams) error {
	const maxRondes = 5
	progress := func(s string) {
		if p.Progress != nil {
			p.Progress(s)
		}
	}
	for ronde := 1; ronde <= maxRondes; ronde++ {
		out, err := pvelocal.Run(ctx, p.Sys, pvelocal.Options{Exe: ResumeExe, Progress: p.Progress})
		if err != nil {
			return err
		}
		if !out.Rebooting {
			return nil
		}
		if ronde == maxRondes {
			break
		}
		progress("Doelhost herstart; wachten op SSH...")
		p.Clock.Sleep(p.FirstWait)
		if err := WaitForSSH(ctx, p.Reconnect, p.Clock, p.Timeout, p.Interval); err != nil {
			return err
		}
		progress("SSH is weer bereikbaar; installatie wordt hervat.")
	}
	return errors.New("te veel herstarts")
}

// Verify controleert het eindresultaat op de doelhost: sys.Run `pveversion` -> CheckPveVersion en
// sys.Run `ip -4 -o addr show dev vmbr0` -> CheckVmbr0IPv4. Eerste fout wordt teruggegeven
// (met de naam van de controle ervoor: "pveversion: ..." of "vmbr0: ...").
func Verify(ctx context.Context, sys pvelocal.Sys) error {
	out, err := sys.Run(ctx, pvelocal.Cmd{Name: "pveversion"})
	if err != nil {
		return fmt.Errorf("pveversion: %w", err)
	}
	if err := CheckPveVersion(out); err != nil {
		return fmt.Errorf("pveversion: %w", err)
	}
	out, err = sys.Run(ctx, pvelocal.Cmd{Name: "ip", Args: []string{"-4", "-o", "addr", "show", "dev", "vmbr0"}})
	if err != nil {
		return fmt.Errorf("vmbr0: %w", err)
	}
	if err := CheckVmbr0IPv4(out); err != nil {
		return fmt.Errorf("vmbr0: %w", err)
	}
	return nil
}

var _ = time.Second
