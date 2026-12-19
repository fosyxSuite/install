package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/pvelocal"
)

// LocalInstallPrompt is de vraag op een kale Debian 13 (exacte tekst).
const LocalInstallPrompt = "FosyxCore op deze server installeren? (yes/no)"

// Vervangbaar in tests.
var (
	osReleasePath = "/etc/os-release"
	isRoot        = func() bool { return os.Geteuid() == 0 }
	headlessRun   = runHeadlessInstall
)

// Hersteld: controleer /etc/os-release lokaal zolang pvelocal.IsDebian13 nog een TODO-stub is.
func isDebian13OSRelease(osRelease string) bool {
	var id, versionID, codename string
	for _, raw := range strings.Split(osRelease, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		v = strings.TrimSpace(v)
		if len(v) >= 2 && ((v[0] == '"' && v[len(v)-1] == '"') || (v[0] == '\'' && v[len(v)-1] == '\'')) {
			v = v[1 : len(v)-1]
		}
		switch strings.TrimSpace(k) {
		case "ID":
			id = strings.ToLower(v)
		case "VERSION_ID":
			versionID = v
		case "VERSION_CODENAME":
			codename = strings.ToLower(v)
		}
	}
	if id != "debian" {
		return false
	}
	return versionID == "13" || strings.HasPrefix(versionID, "13.") || codename == "trixie"
}

// headlessPrecheck geeft "" als dit een Debian 13-server is waarop de installer als root draait.
// Geen Debian 13: geef "geen-debian13". Geen root: geef de melding "Root-rechten zijn nodig om Proxmox VE te installeren; start de installer als root."
func headlessPrecheck() string {
	data, err := os.ReadFile(osReleasePath)
	// Hersteld: gebruik isDebian13OSRelease i.p.v. de stub pvelocal.IsDebian13.
	if err != nil || !isDebian13OSRelease(string(data)) {
		return "geen-debian13"
	}
	if !isRoot() {
		return "Root-rechten zijn nodig om Proxmox VE te installeren; start de installer als root."
	}
	return ""
}

// runLocalDebianGate draait nadat de gebruiker no zei op 'bestaande Proxmox-host'. Geen Debian 13:
// (0, true) zodat het SSH-pad (#3972) doorgaat. Geen root: melding, exitcode 1. Anders de vraag
// LocalInstallPrompt tot yes of no (einde van invoer: exitcode 2); no: (0, false) zonder wijziging;
// yes: (headlessRun(out), false).
func runLocalDebianGate(stdin io.Reader, out output) (code int, proceed bool) {
	switch msg := headlessPrecheck(); msg {
	case "geen-debian13":
		return exitOK, true
	case "":
	default:
		return out.failure(exitFailure, msg), false
	}
	for {
		fmt.Fprintln(out.stdout, LocalInstallPrompt)
		line, err := readRawLine(stdin)
		if err != nil {
			return out.failure(exitUsage, OutsideAnswerHint), false
		}
		if yes, ok := OutsideAnswer(line); ok {
			if !yes {
				return exitOK, false
			}
			return headlessRun(out), false
		}
		fmt.Fprintln(out.stdout, OutsideAnswerHint)
	}
}

// headlessFlags herkent `--headless` en `--resume` in de argumenten van `app proxmox install`.
func headlessFlags(args []string) (headless, resume bool) {
	for _, a := range args {
		headless = headless || a == "--headless"
		resume = resume || a == "--resume"
	}
	return
}

// runHeadlessInstall installeert Proxmox VE via pvelocal.Run (voortgang per stap naar stdout, geen vragen),
// en daarna Core. Fout: out.failure(exitFailure, <fout via out.redact.Redact>). Herstart: meld het en geef exitOK
// (de hervat-eenheid gaat verder). Klaar: installCoreOnLocalHost.
func runHeadlessInstall(out output) int {
	if msg := headlessPrecheck(); msg != "" {
		return out.failure(exitFailure, strings.ReplaceAll(msg, "geen-debian13", "Dit is geen Debian 13 (trixie)."))
	}
	exe, _ := os.Executable()
	opt := pvelocal.Options{Exe: exe, Progress: func(s string) { fmt.Fprintln(out.stdout, s) }}
	res, err := pvelocal.Run(context.Background(), pvelocal.RealSys{}, opt)
	if err != nil {
		return out.failure(exitFailure, out.redact.Redact(err.Error()))
	}
	if res.Rebooting {
		return exitOK
	}
	return installCoreOnLocalHost(context.Background(), out)
}

// installCoreOnLocalHost maakt na de Proxmox-installatie een API-token (adapters.NewMachine(adapters.AdapterReal,
// adapters.Scenario{}).CreateToken), registreert deze host via registerProxmoxHost (naam "pve-local", adres
// uit `hostname --ip-address`, dbPath als in runProxmoxInstall via runLogged) en installeert Core met dezelfde
// automatische keuzes als `app install --auto --yes` (zie install_auto.go) op die host. Geef exitOK bij een
// antwoord op /health, anders exitFailure met de melding van de falende stap. Geen geheimen in uitvoer.
func installCoreOnLocalHost(ctx context.Context, out output) int {
	tokenID, secret, err := adapters.NewMachine(adapters.AdapterReal, adapters.Scenario{}).CreateToken(ctx)
	if err != nil {
		return out.failure(exitFailure, fmt.Sprintf(out.msg["proxmoxStepFailed"], "token", out.redact.Redact(err.Error())))
	}
	out.redact.Add(secret)

	address, err := hostIPAddress(ctx)
	if err != nil {
		return out.failure(exitFailure, fmt.Sprintf(out.msg["proxmoxStepFailed"], "adres", out.redact.Redact(err.Error())))
	}

	// Keuzes zoals de automatische flow: opslag, bridge en naam zijn standaardwaarden,
	// DHCP zonder vast IP. Het wachtwoord staat alleen als verwijzing (env:...), nooit als waarde.
	cfg := installConfig{
		Host:    address,
		Storage: "local-lvm",
		Bridge:  "vmbr0",
		DHCP:    true,
		Name:    wizardDefaultName,
		Domain:  wizardDefaultDomain,
		Admin:   configAdmin{Username: wizardDefaultAdmin, PasswordRef: "env:" + wizardPasswordEnv},
	}
	cfgJSON, err := json.Marshal(cfg)
	if err != nil {
		return out.failure(exitFailure, out.redact.Redact(err.Error()))
	}

	cmd := command{name: "proxmox install"}
	return runLogged(cmd, out, func(out output, dbPath string) int {
		if err := registerProxmoxHost(ctx, dbPath, "pve-local", address, tokenID, secret); err != nil {
			return out.failure(exitFailure, out.msg["hostStore"]+" "+out.redact.Redact(err.Error()))
		}
		installCmd := command{name: "install"}
		args := []string{"--config", "-", "--yes", "--address", address, "--port", "8006", "--token-id", tokenID}
		return runInstall(installCmd, args, adapters.GlobalOptions{Adapter: adapters.AdapterReal},
			bytes.NewReader(cfgJSON), secret, out)
	})
}

// hostIPAddress geeft het eerste adres van `hostname --ip-address`.
func hostIPAddress(ctx context.Context) (string, error) {
	raw, err := exec.CommandContext(ctx, "hostname", "--ip-address").Output()
	if err != nil {
		return "", err
	}
	fields := strings.Fields(string(raw))
	if len(fields) == 0 {
		return "", errors.New("geen IP-adres gevonden")
	}
	return fields[0], nil
}
