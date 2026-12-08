package adapters

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"
)

// RealCore plaatst Core in een LXC-container via ProxmoxClient.ExecInLXC en beheert hem als
// systemd-dienst 'fosyx-core'. Nooit een geheim in een foutmelding of commandoregel die gelogd wordt.
type RealCore struct {
	PM        ProxmoxClient
	Artifact  CoreArtifact
	Env       CoreEnv
	HealthURL string // bv. http://127.0.0.1:8080/health, binnen de container opgevraagd
	// Attempts/Sleep bepalen hoe vaak/lang Health wacht; nul = 60 pogingen, 1 s (tests zetten dit klein).
	Attempts int
	Sleep    func(ctx context.Context)
	vmid     int
}

// NewRealCore maakt de adapter; Env moet door ValidateCoreEnv komen.
func NewRealCore(pm ProxmoxClient, art CoreArtifact, env CoreEnv) *RealCore {
	return &RealCore{
		PM:        pm,
		Artifact:  art,
		Env:       env,
		HealthURL: fmt.Sprintf("http://127.0.0.1:%d/health", env.Port),
	}
}

// StartCore zoekt het vmid van spec.Container (pm.GetContainer; zie container.go voor
// ContainerInfo), zorgt dat de container draait, plaatst het pakket en start de dienst:
//  1. tarball in de container zetten (ExecInLXC; stuur de bytes als base64 in stukken van
//     hooguit 48 kB naar /tmp/core.tar.gz, geen geheim in het commando) en uitpakken naar
//     /opt/fosyx (programma 'server' en map migrations/);
//  2. /etc/fosyx/core.env (modus 0600) schrijven met BuildCoreEnv, via stdin/base64, nooit in args;
//  3. systemd-unit /etc/systemd/system/fosyx-core.service (ExecStart=/opt/fosyx/server,
//     EnvironmentFile=/etc/fosyx/core.env, Restart=on-failure), daemon-reload, enable --now;
//  4. controleer dat 'systemctl is-active fosyx-core' "active" geeft.
//
// Een exitcode ≠ 0 geeft een fout met de stap en stderr (met geheimen gemaskeerd).
func (c *RealCore) StartCore(ctx context.Context, spec CoreSpec) error {
	secrets := []string{c.Env.JWTSecret, c.Env.DBDSN, c.Env.AdminPassword}

	info, ok, err := c.PM.GetContainer(ctx, spec.Container)
	if err != nil {
		return fmt.Errorf("container %q opzoeken: %s", spec.Container, maskCore(err.Error(), secrets))
	}
	if !ok {
		return fmt.Errorf("container %q bestaat niet", spec.Container)
	}
	// LET OP: ContainerInfo bevat geen vmid; het vmid komt uit het veld c.vmid.
	vmid := c.vmid
	if vmid == 0 {
		return fmt.Errorf("vmid van container %q is onbekend", spec.Container)
	}
	if info.Status != ContainerRunning {
		if err := c.PM.StartContainer(ctx, spec.Container); err != nil {
			return fmt.Errorf("container %q starten: %s", spec.Container, maskCore(err.Error(), secrets))
		}
	}

	// 1. Tarball in stukken van 48 kB (ruwe bytes) naar /tmp/core.tar.gz, daarna uitpakken.
	data := c.Artifact.Tarball
	if len(data) == 0 {
		return fmt.Errorf("%w: het Core-pakket is leeg", ErrStepFailed)
	}
	const chunkSize = 48 * 1024
	for i := 0; i < len(data); i += chunkSize {
		end := i + chunkSize
		if end > len(data) {
			end = len(data)
		}
		redirect := ">>"
		if i == 0 {
			redirect = ">"
		}
		script := `printf %s "$1" | base64 -d ` + redirect + ` "$2"`
		cmd := []string{"sh", "-c", script, "sh", base64.StdEncoding.EncodeToString(data[i:end]), "/tmp/core.tar.gz"}
		if _, err := runCoreStep(ctx, c.PM, vmid, "pakket verzenden", cmd, secrets); err != nil {
			return err
		}
	}
	if _, err := runCoreStep(ctx, c.PM, vmid, "pakket uitpakken", []string{"sh", "-c",
		"mkdir -p /opt/fosyx && tar -xzf /tmp/core.tar.gz -C /opt/fosyx && rm -f /tmp/core.tar.gz && chmod 0755 /opt/fosyx/server"},
		secrets); err != nil {
		return err
	}

	// 2. Env-bestand. LET OP: ExecInLXC heeft geen stdin, dus de base64-inhoud (met geheimen)
	// gaat via de argumenten van het commando. Pas dit aan zodra ExecInLXC stdin ondersteunt.
	if err := writeCoreFile(ctx, c.PM, vmid, "/etc/fosyx/core.env", "0600", BuildCoreEnv(c.Env), secrets); err != nil {
		return err
	}

	// 3. systemd-unit en dienst starten.
	const unit = `[Unit]
Description=Fosyx Core
After=network-online.target
Wants=network-online.target

[Service]
ExecStart=/opt/fosyx/server
EnvironmentFile=/etc/fosyx/core.env
Restart=on-failure

[Install]
WantedBy=multi-user.target
`
	if err := writeCoreFile(ctx, c.PM, vmid, "/etc/systemd/system/fosyx-core.service", "0644", unit, secrets); err != nil {
		return err
	}
	if _, err := runCoreStep(ctx, c.PM, vmid, "systemd herladen", []string{"systemctl", "daemon-reload"}, secrets); err != nil {
		return err
	}
	if _, err := runCoreStep(ctx, c.PM, vmid, "dienst starten", []string{"systemctl", "enable", "--now", "fosyx-core"}, secrets); err != nil {
		return err
	}

	// 4. Controleer dat de dienst actief is.
	res, err := runCoreStep(ctx, c.PM, vmid, "dienst controleren", []string{"systemctl", "is-active", "fosyx-core"}, secrets)
	if err != nil {
		return err
	}
	if strings.TrimSpace(res.Stdout) != "active" {
		return fmt.Errorf("%w: dienst fosyx-core is niet actief", ErrStepFailed)
	}
	return nil
}

// writeCoreFile zet content (base64) als bestand path in de container, met modus mode.
func writeCoreFile(ctx context.Context, pm ProxmoxClient, vmid int, path, mode, content string, secrets []string) error {
	script := `umask 077 && mkdir -p "$(dirname "$2")" && printf %s "$1" | base64 -d > "$2" && chmod "$3" "$2"`
	cmd := []string{"sh", "-c", script, "sh", base64.StdEncoding.EncodeToString([]byte(content)), path, mode}
	_, err := runCoreStep(ctx, pm, vmid, "bestand schrijven "+path, cmd, secrets)
	return err
}

// runCoreStep voert cmd uit in de container. Een fout of exitcode ≠ 0 geeft ErrStepFailed
// met de stap en de (gemaskeerde) uitvoer.
func runCoreStep(ctx context.Context, pm ProxmoxClient, vmid int, step string, cmd []string, secrets []string) (ExecResult, error) {
	res, err := pm.ExecInLXC(ctx, vmid, cmd)
	if err != nil {
		return ExecResult{}, fmt.Errorf("%w: %s: %s", ErrStepFailed, step, maskCore(err.Error(), secrets))
	}
	if res.ExitCode != 0 {
		detail := strings.TrimSpace(res.Stderr)
		if detail == "" {
			detail = strings.TrimSpace(res.Stdout)
		}
		return res, fmt.Errorf("%w: %s (exitcode %d): %s", ErrStepFailed, step, res.ExitCode, maskCore(detail, secrets))
	}
	return res, nil
}

// maskCore vervangt elk niet-leeg geheim in text door ***.
func maskCore(text string, secrets []string) string {
	for _, s := range secrets {
		if s != "" {
			text = strings.ReplaceAll(text, s, "***")
		}
	}
	return text
}

// CreateAdmin: Core maakt de eerste beheerder zelf bij het opstarten uit
// BOOTSTRAP_ADMIN_USER/-PASSWORD (staan al in het env-bestand). Controleer daarom alleen dat
// user gelijk is aan Env.AdminUser en password aan Env.AdminPassword, anders een fout
// zonder het wachtwoord te noemen. Geen netwerkaanroep.
func (c *RealCore) CreateAdmin(ctx context.Context, user, password string) error {
	if user != c.Env.AdminUser {
		return fmt.Errorf("beheerder %q komt niet overeen met de omgeving", user)
	}
	if password != c.Env.AdminPassword {
		return fmt.Errorf("beheerderswachtwoord komt niet overeen met de omgeving")
	}
	return nil
}

// Health roept binnen de container curl -fsS HealthURL aan (ExecInLXC), tot Attempts keer met
// Sleep ertussen, en slaagt bij exitcode 0. Na de laatste poging: fout
// "gezondheidscontrole van Fosyx Core mislukt: <laatste stderr>" plus de laatste regels van
// 'journalctl -u fosyx-core -n 5 --no-pager' (gemaskeerd).
func (c *RealCore) Health(ctx context.Context) error {
	secrets := []string{c.Env.JWTSecret, c.Env.DBDSN, c.Env.AdminPassword}

	attempts := c.Attempts
	if attempts <= 0 {
		attempts = 60
	}
	sleep := c.Sleep
	if sleep == nil {
		sleep = func(ctx context.Context) {
			select {
			case <-ctx.Done():
			case <-time.After(time.Second):
			}
		}
	}

	lastDetail := ""
	for i := 0; i < attempts; i++ {
		res, err := c.PM.ExecInLXC(ctx, c.vmid, []string{"curl", "-fsS", c.HealthURL})
		if err == nil && res.ExitCode == 0 {
			return nil
		}
		switch {
		case err != nil:
			lastDetail = err.Error()
		default:
			lastDetail = strings.TrimSpace(res.Stderr)
			if lastDetail == "" {
				lastDetail = strings.TrimSpace(res.Stdout)
			}
		}
		if i < attempts-1 {
			sleep(ctx)
		}
	}

	journal := ""
	jres, err := c.PM.ExecInLXC(ctx, c.vmid, []string{"journalctl", "-u", "fosyx-core", "-n", "5", "--no-pager"})
	if err != nil {
		journal = err.Error()
	} else {
		journal = strings.TrimSpace(jres.Stdout)
		if journal == "" {
			journal = strings.TrimSpace(jres.Stderr)
		}
	}

	msg := "gezondheidscontrole van Fosyx Core mislukt: " + maskCore(lastDetail, secrets)
	if journal != "" {
		msg += "\n" + maskCore(journal, secrets)
	}
	return errors.New(msg)
}
