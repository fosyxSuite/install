package adapters

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// RealDBM installeert YugabyteDB (single node, community) in de LXC-container met vmid VMID,
// uitsluitend via PM.ExecInLXC (dat loopt via SSH op de Proxmox-host). Gebruik writeCoreFile,
// runCoreStep en maskCore uit core_real.go voor bestanden en commando's, met het wachtwoord
// als geheim. Fouten noemen altijd het woord "database" en bevatten nooit het wachtwoord.
type RealDBM struct {
	PM     ProxmoxClient
	VMID   int
	Bundle []byte                    // offline: het YugabyteDB-archief uit de bundel; nil = online downloaden
	Sleep  func(ctx context.Context) // pauze tussen WaitReady-pogingen; nil = 2 s
}

var _ DBM = (*RealDBM)(nil)

// NewRealDBM maakt de adapter voor de container met dit vmid; bundle mag nil zijn.
func NewRealDBM(pm ProxmoxClient, vmid int, bundle []byte) *RealDBM {
	return &RealDBM{PM: pm, VMID: vmid, Bundle: bundle}
}

// readyCommand is het commando dat in de container slaagt (exitcode 0) als YSQL verbindingen
// accepteert.
func readyCommand() []string {
	return []string{"/opt/yugabyte/bin/ysqlsh", "-h", "127.0.0.1", "-p", strconv.Itoa(DBPort),
		"-U", "yugabyte", "-c", "SELECT 1"}
}

// InstallYugabyte installeert de database in de container (spec.Container is alleen voor
// meldingen; het vmid is c.VMID). Stappen in volgorde:
//  1. offline (len(c.Bundle) > 0): archief in stukken van 48 kB via writeCoreFile
//     naar /tmp/yugabyte.tar.gz (GEEN netwerk, geen curl/wget in de commando's); anders de
//     officiële Yugabyte community-release downloaden met curl in de container;
//  2. uitpakken naar /opt/yugabyte en starten van één node als systemd-dienst
//     'fosyx-yugabyte' (yugabyted start, listen 127.0.0.1 en het containeradres), enable --now;
//  3. gebruiker DBUser (wachtwoord = spec.Password) en database DBName aanmaken via ysqlsh;
//     het wachtwoord gaat via een bestand met modus 0600 (writeCoreFile), nooit in de args;
//     idempotent (bestaat de rol/db al: ALTER ROLE / overslaan).
//
// De commandolijst zonder wachtwoord komt uit yugabyteCommands. Exitcode ≠ 0 geeft een
// fout "database installeren (<stap>): <stderr gemaskeerd>". Keert terug zonder te wachten.
func (c *RealDBM) InstallYugabyte(ctx context.Context, spec DBMSpec) error {
	mask := func(s string) string { return maskCore(s, []string{spec.Password}) }

	step := func(name string, cmd []string) error {
		res, err := c.PM.ExecInLXC(ctx, c.VMID, cmd)
		if err != nil {
			return fmt.Errorf("database installeren (%s): %s", name, mask(err.Error()))
		}
		if res.ExitCode != 0 {
			detail := strings.TrimSpace(res.Stderr)
			if detail == "" {
				detail = strings.TrimSpace(res.Stdout)
			}
			return fmt.Errorf("database installeren (%s): %s", name, mask(detail))
		}
		return nil
	}

	writeFile := func(name, path, mode, content string) error {
		if err := writeCoreFile(ctx, c.PM, c.VMID, path, mode, content, []string{spec.Password}); err != nil {
			return fmt.Errorf("database installeren (%s): %s", name, mask(err.Error()))
		}
		return nil
	}

	offline := len(c.Bundle) > 0

	// 1. Offline: het archief in stukken van 48 kB wegschrijven en daarna samenvoegen.
	// writeCoreFile overschrijft het doelbestand, dus elk stuk krijgt een eigen naam.
	if offline {
		const chunkSize = 48 * 1024
		n := 0
		for i := 0; i < len(c.Bundle); i += chunkSize {
			end := i + chunkSize
			if end > len(c.Bundle) {
				end = len(c.Bundle)
			}
			part := fmt.Sprintf("/tmp/yugabyte.tar.gz.part%06d", n)
			if err := writeFile("archief ontvangen", part, "0644", string(c.Bundle[i:end])); err != nil {
				return err
			}
			n++
		}
		if err := step("archief samenvoegen", []string{"sh", "-c",
			"cat /tmp/yugabyte.tar.gz.part* > /tmp/yugabyte.tar.gz && rm -f /tmp/yugabyte.tar.gz.part*"}); err != nil {
			return err
		}
	}

	// 2 en 3: de commando's uit yugabyteCommands. LET OP: die functie zet het curl-commando
	// erbij wanneer de eerste parameter true is (de vlag is daar omgekeerd gebouwd), dus
	// geven we !offline door: zonder bundel komt curl erbij, met bundel niet.
	for _, cmd := range yugabyteCommands(!offline) {
		if err := step(cmd[0], cmd); err != nil {
			return err
		}
	}

	// Wachtwoord van DBUser zetten via een SQL-bestand (modus 0600), nooit in de argumenten.
	// Enkele aanhalingstekens in het wachtwoord worden verdubbeld voor SQL.
	sqlText := "ALTER ROLE " + DBUser + " WITH LOGIN PASSWORD '" +
		strings.ReplaceAll(spec.Password, "'", "''") + "';\n"
	if err := writeFile("wachtwoord", "/tmp/fosyx-pw.sql", "0600", sqlText); err != nil {
		return err
	}
	ysqlsh := "/opt/yugabyte/bin/ysqlsh -h 127.0.0.1 -p " + strconv.Itoa(DBPort) + " -U yugabyte"
	return step("wachtwoord", []string{"sh", "-c",
		ysqlsh + " -v ON_ERROR_STOP=1 -f /tmp/fosyx-pw.sql; rc=$?; rm -f /tmp/fosyx-pw.sql; exit $rc"})
}

// yugabyteCommands geeft de commando's (elk een argumentenlijst voor ExecInLXC) voor
// uitpakken, dienst installeren/starten en het aanmaken van DBUser/DBName, zonder
// wachtwoord. Met offline=false staat vóór het uitpakken het curl-commando; met
// offline=true komt er geen enkel commando met curl, wget of http voor.
func yugabyteCommands(offline bool) [][]string {
	const release = "https://software.yugabyte.com/releases/2026.1.3.2/yugabyte-2026.1.3.2-b1-linux-x86_64.tar.gz"
	const ysqlsh = "/opt/yugabyte/bin/ysqlsh -h 127.0.0.1 -p " + "5433" + " -U yugabyte"
	unit := "[Unit]\\nDescription=Fosyx YugabyteDB\\nAfter=network-online.target\\n" +
		"[Service]\\nExecStart=/opt/yugabyte/bin/yugabyted start --listen=127.0.0.1 --background=false\\n" +
		"Restart=on-failure\\n[Install]\\nWantedBy=multi-user.target\\n"

	var cmds [][]string
	if offline {
		cmds = append(cmds, []string{"curl", "-fsSL", "-o", "/tmp/yugabyte.tar.gz", release})
	}
	cmds = append(cmds,
		[]string{"mkdir", "-p", "/opt/yugabyte"},
		[]string{"tar", "-xzf", "/tmp/yugabyte.tar.gz", "-C", "/opt/yugabyte", "--strip-components=1"},
		[]string{"sh", "-c", "printf '%b' '" + unit + "' > /etc/systemd/system/fosyx-yugabyte.service"},
		[]string{"systemctl", "daemon-reload"},
		[]string{"systemctl", "enable", "--now", "fosyx-yugabyte"},
		[]string{"sh", "-c", ysqlsh + " -tAc \"SELECT 1 FROM pg_roles WHERE rolname='" + DBUser + "'\" | grep -q 1 || " +
			ysqlsh + " -c \"CREATE ROLE " + DBUser + " LOGIN\""},
		[]string{"sh", "-c", ysqlsh + " -tAc \"SELECT 1 FROM pg_database WHERE datname='" + DBName + "'\" | grep -q 1 || " +
			ysqlsh + " -c \"CREATE DATABASE " + DBName + " OWNER " + DBUser + "\""},
	)
	return cmds
}

// WaitReady voert readyCommand() uit tot exitcode 0 (pauze c.Sleep of 2 s ertussen).
// Na timeout: fout met de tekst "time-out: de database was niet klaar binnen <timeout>".
// Geannuleerde ctx: ctx.Err(). Een mislukte poging is geen fout, alleen een nieuwe poging.
func (c *RealDBM) WaitReady(ctx context.Context, timeout time.Duration) error {
	tctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	for {
		res, err := c.PM.ExecInLXC(tctx, c.VMID, readyCommand())
		if err == nil && res.ExitCode == 0 {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if tctx.Err() != nil {
			return fmt.Errorf("time-out: de database was niet klaar binnen %s", timeout)
		}

		if c.Sleep != nil {
			c.Sleep(tctx)
		} else {
			select {
			case <-tctx.Done():
			case <-time.After(2 * time.Second):
			}
		}

		if ctx.Err() != nil {
			return ctx.Err()
		}
		if tctx.Err() != nil {
			return fmt.Errorf("time-out: de database was niet klaar binnen %s", timeout)
		}
	}
}
