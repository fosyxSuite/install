package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/hostkeys"
	"fosyxinstaller/features/hosts"
)

// proxmoxArgs zijn de opties van `app proxmox install`.
type proxmoxArgs struct {
	Local       bool
	DryRun      bool
	Name        string // hostnaam voor registratie; standaard "pve-local" (lokaal) of "pve-remote" (SSH)
	SSH         string // "user@adres" van een kale Debian-machine; leeg = lokaal
	Fingerprint string // verwachte SSH-hostsleutel "SHA256:..."
	Identity    string // pad naar een SSH-privésleutel (optioneel)
}

// proxmoxCommands zijn de commando's voor het installeren van Proxmox; run.go hangt ze aan de tabel.
func proxmoxCommands() []command {
	return []command{{
		name: "proxmox install",
		examples: []string{
			"app proxmox install --local --dry-run --adapter fake",
			"app proxmox install --local --name pve1",
			"app proxmox install --ssh root@192.0.2.10 --hostkey-fingerprint SHA256:abc... --adapter fake",
		},
	}}
}

// parseProxmoxArgs leest --local, --ssh, --hostkey-fingerprint, --identity, --dry-run en --name
// met een flag.FlagSet (uitvoer naar io.Discard). Fout (de aanroeper maakt er exitcode 2 van) bij:
// onbekende vlag, losse argumenten, of niet precies één van --local en --ssh, of --ssh zonder
// --hostkey-fingerprint. Name is standaard "pve-local", bij --ssh "pve-remote".
func parseProxmoxArgs(args []string) (proxmoxArgs, error) {
	var a proxmoxArgs
	fs := flag.NewFlagSet("proxmox install", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.BoolVar(&a.Local, "local", false, "installeer op deze host")
	fs.BoolVar(&a.DryRun, "dry-run", false, "toon de stappen zonder iets te wijzigen")
	fs.StringVar(&a.Name, "name", "", "hostnaam voor registratie")
	fs.StringVar(&a.SSH, "ssh", "", "installeer op afstand via user@adres")
	fs.StringVar(&a.Fingerprint, "hostkey-fingerprint", "", "verwachte SSH-hostsleutel")
	fs.StringVar(&a.Identity, "identity", "", "pad naar SSH-privésleutel")
	if err := fs.Parse(args); err != nil {
		return proxmoxArgs{}, err
	}
	if fs.NArg() > 0 {
		return proxmoxArgs{}, fmt.Errorf("onverwacht argument: %q", fs.Arg(0))
	}
	if a.Local == (a.SSH != "") {
		return proxmoxArgs{}, errors.New("--local of --ssh is verplicht (niet allebei)")
	}
	if a.SSH != "" && a.Fingerprint == "" {
		return proxmoxArgs{}, errors.New("--hostkey-fingerprint is verplicht bij --ssh")
	}
	if a.Name == "" {
		a.Name = "pve-local"
		if a.SSH != "" {
			a.Name = "pve-remote"
		}
	}
	return a, nil
}

// formatProxmoxSteps geeft de stappenlijst als tekst: een kopregel (msg["proxmoxPlanHead"] bij dryRun,
// anders msg["proxmoxRunHead"]) en per stap een genummerde regel "1. <label>" met het label uit
// msg["proxmoxStep."+stapnaam]. Eindigt met een newline.
func formatProxmoxSteps(steps []string, dryRun bool, msg messages) string {
	var b strings.Builder
	head := msg["proxmoxRunHead"]
	if dryRun {
		head = msg["proxmoxPlanHead"]
	}
	b.WriteString(head)
	b.WriteString("\n")
	for i, stap := range steps {
		fmt.Fprintf(&b, "%d. %s\n", i+1, msg["proxmoxStep."+stap])
	}
	return b.String()
}

// undoProxmoxSteps draait de gelukte stappen in omgekeerde volgorde terug met m.Undo en geeft de
// fouten terug (een mislukte Undo stopt het terugdraaien niet).
func undoProxmoxSteps(ctx context.Context, m adapters.Machine, done []string) []error {
	var errs []error
	for i := len(done) - 1; i >= 0; i-- {
		if err := m.Undo(ctx, done[i]); err != nil {
			errs = append(errs, err)
		}
	}
	return errs
}

// registerProxmoxHost maakt het hostrecord: openHostRepo(dbPath) en repo.Add met het adres, Port 8006,
// AuthType hosts.AuthToken, TokenID en het geheim. Geef de fout terug zonder het geheim erin.
func registerProxmoxHost(ctx context.Context, dbPath, name, address, tokenID, secret string) error {
	repo, closeDB, err := openHostRepo(dbPath)
	if err != nil {
		return errors.New(strings.ReplaceAll(err.Error(), secret, "[verborgen]"))
	}
	defer closeDB()

	_, err = repo.Add(ctx, hosts.AddInput{
		Name:     name,
		Address:  address,
		Port:     8006,
		AuthType: hosts.AuthToken,
		TokenID:  tokenID,
		Secret:   []byte(secret),
	})
	if err != nil {
		return errors.New(strings.ReplaceAll(err.Error(), secret, "[verborgen]"))
	}
	return nil
}

// verifyRemoteKey haalt de hostsleutel op (zonder te vertrouwen) en vergelijkt die met want
// (beide genormaliseerd met hostkeys.NormalizeFingerprint). Geeft de genormaliseerde sleutel terug,
// of een fout bij een ongeldige invoer, een mislukte ophaling of een verschil.
func verifyRemoteKey(ctx context.Context, ssh adapters.SSHClient, addr, want string, msg messages) (string, error) {
	w, err := hostkeys.NormalizeFingerprint(want)
	if err != nil {
		return "", errors.New(msg["trustBadFlag"])
	}
	shown, err := ssh.HostKeyFingerprint(ctx, addr)
	if err != nil {
		return "", fmt.Errorf(msg["sshConnectFailed"], addr, err)
	}
	got, err := hostkeys.NormalizeFingerprint(shown)
	if err != nil || got != w {
		return "", fmt.Errorf(msg["trustMismatch"], addr, w, shown)
	}
	return w, nil
}

// remoteMachine kiest de Machine voor --ssh: verifieert de sleutel, verbindt en geeft bij de fake
// adapter NewMachine(kind, sc), anders adapters.NewRemoteMachine(ssh). Geeft ook het adres (zonder user).
func remoteMachine(ctx context.Context, a proxmoxArgs, kind string, sc adapters.Scenario, msg messages) (adapters.Machine, string, string, error) {
	user, addr, err := parseSSHTarget(a.SSH)
	if err != nil {
		return nil, "", "", err
	}
	ssh := adapters.NewSSH(kind, sc)
	fp, err := verifyRemoteKey(ctx, ssh, addr, a.Fingerprint, msg)
	if err != nil {
		return nil, "", "", err
	}
	var pem []byte
	if a.Identity != "" {
		if pem, err = os.ReadFile(a.Identity); err != nil {
			return nil, "", "", fmt.Errorf(msg["sshConnectFailed"], addr, errors.New("sleutelbestand niet te lezen"))
		}
	}
	if err := ssh.Connect(ctx, adapters.SSHTarget{Addr: addr, User: user, PrivateKeyPEM: pem, Fingerprint: fp}); err != nil {
		return nil, "", "", fmt.Errorf(msg["sshConnectFailed"], addr, err)
	}
	if kind == adapters.AdapterFake {
		return adapters.NewMachine(kind, sc), addr, fp, nil
	}
	return adapters.NewRemoteMachine(ssh), addr, fp, nil
}

// runProxmoxInstall voert `app proxmox install` uit (lokaal of via --ssh).
func runProxmoxInstall(cmd command, args []string, opts adapters.GlobalOptions, out output) int {
	a, err := parseProxmoxArgs(args)
	if err != nil {
		return out.failure(exitUsage, out.msg["proxmoxArgs"]+"\n"+commandHelp(cmd, out.msg))
	}
	kind, err := adapters.ParseAdapterKind(firstNonEmpty(opts.Adapter, os.Getenv(adapters.EnvAdapter)))
	if err != nil {
		return out.adapterError(err)
	}
	sc, err := adapters.LoadScenarioRef(firstNonEmpty(opts.Scenario, os.Getenv(adapters.EnvScenario)))
	if err != nil {
		return out.adapterError(err)
	}
	ctx := context.Background()
	m, address, fp := adapters.NewMachine(kind, sc), "127.0.0.1", ""
	if a.SSH != "" {
		if m, address, fp, err = remoteMachine(ctx, a, kind, sc, out.msg); err != nil {
			return out.failure(exitFailure, err.Error())
		}
	}

	info, err := m.Detect(ctx)
	if err == nil {
		err = adapters.CheckMachineSupported(info)
	}
	if err != nil {
		return out.failure(exitFailure, fmt.Sprintf(out.msg["proxmoxUnsupported"], err.Error()))
	}

	steps := adapters.ProxmoxInstallSteps()
	if a.DryRun {
		if opts.JSON {
			return out.json(map[string]any{"dry_run": true, "steps": steps})
		}
		return out.text(formatProxmoxSteps(steps, true, out.msg))
	}

	var done []string
	for _, step := range steps {
		if err := m.Apply(ctx, step); err != nil {
			text := fmt.Sprintf(out.msg["proxmoxStepFailed"], step, err) + "\n" + out.msg["proxmoxRolledBack"]
			for _, uerr := range undoProxmoxSteps(ctx, m, done) {
				text += "\n" + fmt.Sprintf(out.msg["proxmoxRollbackWarn"], uerr)
			}
			return out.failure(exitFailure, text)
		}
		done = append(done, step)
	}

	tokenID, secret, err := m.CreateToken(ctx)
	if err != nil {
		return out.failure(exitFailure, fmt.Sprintf(out.msg["proxmoxStepFailed"], "token", err))
	}
	out.redact.Add(secret)

	return runLogged(cmd, out, func(out output, dbPath string) int {
		if err := registerProxmoxHost(ctx, dbPath, a.Name, address, tokenID, secret); err != nil {
			return out.failure(exitFailure, out.msg["hostStore"]+" "+err.Error())
		}
		if fp != "" {
			if err := saveRemoteHostKey(ctx, dbPath, a.Name, fp); err != nil {
				return out.failure(exitFailure, out.msg["trustStore"]+" "+err.Error())
			}
		}
		if opts.JSON {
			return out.json(map[string]any{"host": a.Name, "steps": steps, "registered": true})
		}
		return out.text(formatProxmoxSteps(steps, false, out.msg) + fmt.Sprintf(out.msg["proxmoxDone"], a.Name))
	})
}
