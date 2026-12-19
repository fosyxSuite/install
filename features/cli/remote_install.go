package cli

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/hostkeys"
	"fosyxinstaller/features/remote"
	"fosyxinstaller/platform"
)

// Teksten van het SSH-pad (#3972).
const (
	remoteIntro = "Deze machine is geen Debian 13. De installer moet daarom verbinden met een Debian 13-host " +
		"waarop FosyxCore komt (Proxmox VE wordt daar eerst headless geïnstalleerd). Je moet sudoer zijn op die host."
	remoteAskConn     = "Verbinden met (bijvoorbeeld admin@servername of admin@servername:2222; poort 22 is standaard):"
	remoteAskPassword = "Wachtwoord (wordt niet getoond, alleen voor deze sessie):"
	remoteKeyIntro    = "De hostsleutel van %s heeft vingerafdruk %s. Vertrouw je deze host en wil je doorgaan? (yes/no)"
)

// Vervangbaar in tests.
var (
	remoteConnFor = func(kind string, _ adapters.Scenario) remote.Conn { return remote.NewConn(kind) }
	remoteClock   = remote.Clock{Now: time.Now, Sleep: time.Sleep}
	remoteInstall = remote.Install
	remoteCore    = installCoreOnRemoteHost
	// remoteSSHOverride is de sudo-SSH van de lopende SSH-installatie. Is hij niet nil, dan bouwen
	// runInstall (install.go, bij adapters.NewSetSSH) en install_core_real.go (idem) hun adapterset met
	// adapters.NewSetWithSSH(r.kind, sc, r.real, remoteSSHOverride) in plaats van NewSetSSH.
	remoteSSHOverride adapters.SSHClient
)

// runRemoteGate is het SSH-pad voor een machine die geen Debian 13 is (stdin = de gewone stdin).
// Alles binnen runLogged(command{name: "proxmox install"}, ...) zodat dbPath bekend is. Stappen:
//  1. Toon remoteIntro. w := wizardIO{in: bufio.NewReader(stdin), out: out, raw: stdin}. askRemoteTarget(w).
//     EOF: exitUsage met out.msg["wizardAborted"]. out.redact.Add(wachtwoord) direct na het lezen.
//  2. conn := remoteConnFor(kind, sc) (kind/sc uit opts.Adapter / adapters.EnvAdapter en opts.Scenario /
//     adapters.EnvScenario, zoals runProxmoxInstall; fout: out.adapterError). confirmRemoteHostKey; (code,false) = stoppen met code.
//  3. conn.Connect(ctx, t.Addr(), t.User, wachtwoord, vingerafdruk): fout -> out.failure(exitFailure,
//     remote.ExplainConnectError(err, t)). Daarna checkRemoteTarget; fout -> out.failure(exitFailure, fout.Error()).
//     Tot hier is er niets op de doelhost gewijzigd.
//  4. saveRemoteHostKey(ctx, dbPath, t.Host, vingerafdruk). sys := &remote.RemoteSys{Conn: conn, Password: ww}.
//     remoteInstall(ctx, remote.InstallParams{Sys: sys, Reconnect: opnieuw verbinden met dezelfde gegevens,
//     Clock: remoteClock, FirstWait: 20s, Timeout: 10 minuten, Interval: 5s, Progress: regel naar out.stdout}).
//     Fout bij het wachten op SSH: out.failure(exitFailure, remote.ExplainConnectError(err, t)); andere fout:
//     out.failure(exitFailure, out.redact.Redact(err.Error())).
//  5. remote.Verify(ctx, sys) (fout: exitFailure), dan return remoteCore(ctx, conn, t, ww, out).
//
// Het wachtwoord komt nergens in uitvoer, --json, logs of argumenten; sluit conn aan het einde (defer).
func runRemoteGate(stdin io.Reader, opts adapters.GlobalOptions, out output) int {
	return runLogged(command{name: "proxmox install"}, out, func(out output, dbPath string) int {
		ctx := context.Background()

		if code := out.text(remoteIntro + "\n"); code != exitOK {
			return code
		}
		w := wizardIO{in: bufio.NewReader(stdin), out: out, raw: stdin}
		t, ww, err := askRemoteTarget(w)
		if err != nil {
			if errors.Is(err, io.EOF) {
				return out.failure(exitUsage, out.msg["wizardAborted"])
			}
			return out.failure(exitFailure, err.Error())
		}
		out.redact.Add(ww)

		kind, err := adapters.ParseAdapterKind(firstNonEmpty(opts.Adapter, os.Getenv(adapters.EnvAdapter)))
		if err != nil {
			return out.adapterError(err)
		}
		sc, err := adapters.LoadScenarioRef(firstNonEmpty(opts.Scenario, os.Getenv(adapters.EnvScenario)))
		if err != nil {
			return out.adapterError(err)
		}
		conn := remoteConnFor(kind, sc)
		defer func() { _ = conn.Close() }()

		fp, code, ok := confirmRemoteHostKey(ctx, w, conn, t, dbPath)
		if !ok {
			return code
		}

		if err := conn.Connect(ctx, t.Addr(), t.User, ww, fp); err != nil {
			return out.failure(exitFailure, remote.ExplainConnectError(err, t))
		}
		if err := checkRemoteTarget(ctx, conn, t, ww); err != nil {
			return out.failure(exitFailure, err.Error())
		}

		if err := saveRemoteHostKey(ctx, dbPath, t.Host, fp); err != nil {
			return out.failure(exitFailure, out.msg["trustStore"]+" "+err.Error())
		}

		sys := &remote.RemoteSys{Conn: conn, Password: ww}
		// sshErr is de uitkomst van de laatste verbindingspoging; WaitForSSH stopt met de laatste fout.
		var sshErr error
		reconnect := func(ctx context.Context) error {
			sshErr = conn.Connect(ctx, t.Addr(), t.User, ww, fp)
			return sshErr
		}
		err = remoteInstall(ctx, remote.InstallParams{
			Sys:       sys,
			Reconnect: reconnect,
			Clock:     remoteClock,
			FirstWait: 20 * time.Second,
			Timeout:   10 * time.Minute,
			Interval:  5 * time.Second,
			Progress:  func(line string) { _ = out.text(line + "\n") },
		})
		if err != nil {
			if sshErr != nil {
				return out.failure(exitFailure, remote.ExplainConnectError(err, t))
			}
			return out.failure(exitFailure, out.redact.Redact(err.Error()))
		}

		if err := remote.Verify(ctx, sys); err != nil {
			return out.failure(exitFailure, err.Error())
		}
		return remoteCore(ctx, conn, t, ww, out)
	})
}

// askRemoteTarget toont remoteAskConn en leest een regel (readWizardLine); remote.ParseConnString;
// bij een fout: toon de tekst van de fout (bevat "user@host of user@host:poort") en vraag opnieuw (geen limiet).
// Toon daarna remoteAskPassword en lees met readWizardSecret (geen echo); leeg = opnieuw vragen.
// Geeft (target, wachtwoord, nil); io.EOF bij einde van invoer.
func askRemoteTarget(w wizardIO) (remote.Target, string, error) {
	var target remote.Target
	for {
		if code := w.out.text(remoteAskConn + "\n"); code != exitOK {
			return remote.Target{}, "", errors.New("verbindingsvraag kan niet worden getoond")
		}
		line, err := readWizardLine(w)
		if err != nil {
			return remote.Target{}, "", err
		}
		t, perr := remote.ParseConnString(line)
		if perr != nil {
			if code := w.out.text(perr.Error() + "\n"); code != exitOK {
				return remote.Target{}, "", errors.New("foutmelding kan niet worden getoond")
			}
			continue
		}
		target = t
		break
	}

	for {
		if code := w.out.text(remoteAskPassword + "\n"); code != exitOK {
			return remote.Target{}, "", errors.New("wachtwoordvraag kan niet worden getoond")
		}
		password, err := readWizardSecret(w)
		if err != nil {
			return remote.Target{}, "", err
		}
		if password == "" {
			continue
		}
		return target, password, nil
	}
}

// confirmRemoteHostKey haalt de vingerafdruk op (conn.HostKeyFingerprint(ctx, t.Addr()); fout: exitFailure met
// remote.ExplainConnectError) en normaliseert (hostkeys.NormalizeFingerprint). Bewaarde sleutel voor naam
// t.Host uit SQLite (platform.OpenDB("sqlite:"+dbPath), platform.Migrate, hostkeys.NewRepository(db, nil).Get).
// hostkeys.Decide: DecisionChanged -> exitFailure met een melding die host, nieuwe en bewaarde sleutel noemt
// (er wordt niet verbonden); DecisionKnown -> doorgaan zonder vraag; DecisionAsk -> toon
// fmt.Sprintf(remoteKeyIntro, t.Host, fp) en lees regels (readWizardLine) tot "yes" (hoofdletters
// genegeerd: doorgaan) of "no" (stoppen met exitOK, niets gewijzigd); iets anders: vraag opnieuw; EOF: exitUsage.
// Geeft (vingerafdruk, code, doorgaan).
func confirmRemoteHostKey(ctx context.Context, w wizardIO, conn remote.Conn, t remote.Target, dbPath string) (string, int, bool) {
	raw, err := conn.HostKeyFingerprint(ctx, t.Addr())
	if err != nil {
		return "", w.out.failure(exitFailure, remote.ExplainConnectError(err, t)), false
	}
	fp, err := hostkeys.NormalizeFingerprint(raw)
	if err != nil {
		return "", w.out.failure(exitFailure, "ongeldige vingerafdruk van "+t.Host+": "+err.Error()), false
	}

	db, err := platform.OpenDB("sqlite:" + dbPath)
	if err != nil {
		return "", w.out.failure(exitFailure, "hostsleutelopslag: "+err.Error()), false
	}
	defer db.Close()
	if err := platform.Migrate(db); err != nil {
		return "", w.out.failure(exitFailure, "hostsleutelopslag: "+err.Error()), false
	}
	stored, has, err := hostkeys.NewRepository(db, nil).Get(ctx, t.Host)
	if err != nil {
		return "", w.out.failure(exitFailure, "hostsleutelopslag: "+err.Error()), false
	}

	switch hostkeys.Decide(stored, has, fp) {
	case hostkeys.DecisionChanged:
		msg := fmt.Sprintf("De hostsleutel van %s is gewijzigd: nieuw %s, bewaard %s. "+
			"Verbinding geweigerd; er is niets gewijzigd.", t.Host, fp, stored)
		return fp, w.out.failure(exitFailure, msg), false
	case hostkeys.DecisionKnown:
		return fp, exitOK, true
	}

	if code := w.out.text(fmt.Sprintf(remoteKeyIntro, t.Host, fp) + "\n"); code != exitOK {
		return fp, code, false
	}
	for {
		line, err := readWizardLine(w)
		if err != nil {
			if errors.Is(err, io.EOF) {
				return fp, exitUsage, false
			}
			return fp, w.out.failure(exitFailure, "invoer lezen mislukt: "+err.Error()), false
		}
		switch strings.ToLower(strings.TrimSpace(line)) {
		case "yes":
			return fp, exitOK, true
		case "no":
			return fp, exitOK, false
		}
		if code := w.out.text("Antwoord yes of no.\n"); code != exitOK {
			return fp, code, false
		}
	}
}

// checkRemoteTarget controleert op de verbonden doelhost zonder iets te wijzigen:
// conn.RunStdin(ctx, remote.SudoCheckCmd, remote.SudoStdin(ww, "")) -> remote.ClassifySudoCheck(res, err, t);
// daarna conn.RunStdin(ctx, "cat /etc/os-release", "") -> remote.CheckTargetDebian13(res.Stdout)
// (exitcode ongelijk aan 0 of fout: "kan /etc/os-release op <host> niet lezen").
func checkRemoteTarget(ctx context.Context, conn remote.Conn, t remote.Target, ww string) error {
	res, err := conn.RunStdin(ctx, remote.SudoCheckCmd, remote.SudoStdin(ww, ""))
	if err := remote.ClassifySudoCheck(res, err, t); err != nil {
		return err
	}

	res, err = conn.RunStdin(ctx, "cat /etc/os-release", "")
	if err != nil || res.ExitCode != 0 {
		return fmt.Errorf("kan /etc/os-release op %s niet lezen", t.Host)
	}
	return remote.CheckTargetDebian13(res.Stdout)
}

// installCoreOnRemoteHost doet na de Proxmox-installatie hetzelfde als installCoreOnLocalHost
// (pvelocal_cmd.go): neem dat over en pas aan:
//   - ssh := &remote.SudoSSH{Conn: conn, Password: ww}; verwijder een oud token met
//     ssh.Run(ctx, "pveum user token remove root@pam fosyx") (uitkomst negeren) en maak een nieuw met
//     adapters.NewRemoteMachine(ssh).CreateToken(ctx); out.redact.Add(secret).
//   - adres = t.Host; hostnaam voor registratie "pve-" + t.Host; registerProxmoxHost zoals lokaal.
//   - zet remoteSSHOverride = ssh (herstel op nil met defer) en roep runInstall aan met --address t.Host
//     --port 8006 --token-id, dezelfde installConfig en GlobalOptions{Adapter: adapters.AdapterReal} als lokaal
//     (bij de nepadapter: opts.Adapter van de aanroeper, zodat tests werken).
//   - pas in install.go en install_core_real.go de adapterset aan zoals bij remoteSSHOverride staat.
//
// Geef exitOK als Core op /health antwoordt, anders exitFailure met de falende stap. Geen geheimen in uitvoer.
func installCoreOnRemoteHost(ctx context.Context, conn remote.Conn, t remote.Target, ww string, out output) int {
	ssh := &remote.SudoSSH{Conn: conn, Password: ww}
	out.redact.Add(ww)

	// Een oud token mag al bestaan; de uitkomst van het verwijderen wordt bewust genegeerd.
	_, _ = ssh.Run(ctx, "pveum user token remove root@pam fosyx")
	tokenID, secret, err := adapters.NewRemoteMachine(ssh).CreateToken(ctx)
	if err != nil {
		return out.failure(exitFailure, fmt.Sprintf(out.msg["proxmoxStepFailed"], "token", out.redact.Redact(err.Error())))
	}
	out.redact.Add(secret)

	// Keuzes zoals bij installCoreOnLocalHost: standaardopslag, bridge en naam, DHCP zonder vast IP.
	// Het wachtwoord staat alleen als verwijzing (env:...), nooit als waarde.
	address := t.Host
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

	// De installatie op de externe host gebruikt de sudo-SSH via remoteSSHOverride.
	remoteSSHOverride = ssh
	defer func() { remoteSSHOverride = nil }()

	cmd := command{name: "proxmox install"}
	return runLogged(cmd, out, func(out output, dbPath string) int {
		if err := registerProxmoxHost(ctx, dbPath, "pve-"+t.Host, address, tokenID, secret); err != nil {
			return out.failure(exitFailure, out.msg["hostStore"]+" "+out.redact.Redact(err.Error()))
		}
		installCmd := command{name: "install"}
		args := []string{"--config", "-", "--yes", "--address", address, "--port", "8006", "--token-id", tokenID}
		// runInstall geeft exitOK alleen als de health-stap van Core slaagt.
		return runInstall(installCmd, args, adapters.GlobalOptions{Adapter: adapters.AdapterReal},
			bytes.NewReader(cfgJSON), secret, out)
	})
}

var _ = bufio.NewReader
