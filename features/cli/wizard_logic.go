package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/hosts"
	"fosyxinstaller/features/state"
)

// wizardDefaults stelt de voorgestelde waarden samen uit de host.
// Opslag: eerste storage waarvan Content "rootdir" bevat (anders de eerste). Bridge: de eerste.
// Host: hostNames[0] als die er zijn, anders "pve1". DHCP=true, Name=wizardDefaultName,
// Domain=wizardDefaultDomain, AdminUser=wizardDefaultAdmin. Lege lijsten geven lege Storage/Bridge.
func wizardDefaults(storages []adapters.Storage, bridges []adapters.Bridge, hostNames []string) wizardAnswers {
	a := wizardAnswers{
		Host:      "pve1",
		DHCP:      true,
		Name:      wizardDefaultName,
		Domain:    wizardDefaultDomain,
		AdminUser: wizardDefaultAdmin,
	}
	if len(hostNames) > 0 {
		a.Host = hostNames[0]
	}
	if len(storages) > 0 {
		a.Storage = storages[0].Name
		for _, s := range storages {
			found := false
			for _, c := range s.Content {
				if c == "rootdir" {
					found = true
					break
				}
			}
			if found {
				a.Storage = s.Name
				break
			}
		}
	}
	if len(bridges) > 0 {
		a.Bridge = bridges[0].Name
	}
	return a
}

// pickOption verwerkt een antwoord op een keuzevraag. Leeg (na trimmen) = def.
// Een getal 1..len(options) kiest die optie; een naam die exact in options staat ook
// (hoofdletterongevoelig, geef de optie in de oorspronkelijke schrijfwijze terug).
// Is er geen optie (options leeg), dan is elke niet-lege tekst geldig. Anders ok=false.
func pickOption(input string, options []string, def string) (value string, ok bool) {
	s := strings.TrimSpace(input)
	if s == "" {
		return def, true
	}
	if len(options) == 0 {
		return s, true
	}
	if n, err := strconv.Atoi(s); err == nil {
		if n >= 1 && n <= len(options) {
			return options[n-1], true
		}
		return "", false
	}
	for _, o := range options {
		if strings.EqualFold(o, s) {
			return o, true
		}
	}
	return "", false
}

// parseYesNo leest j/ja/y/yes (true) en n/nee/no (false), hoofdletterongevoelig, getrimd.
// Leeg = def. Iets anders: ok=false.
func parseYesNo(input string, def bool) (yes, ok bool) {
	switch strings.ToLower(strings.TrimSpace(input)) {
	case "":
		return def, true
	case "j", "ja", "y", "yes":
		return true, true
	case "n", "nee", "no":
		return false, true
	}
	return false, false
}

// wizardConfig zet de antwoorden om naar een installConfig. IP leeg + DHCP=true geeft dhcp.
// Admin.PasswordRef is "env:"+wizardPasswordEnv als AdminPassword gevuld is, anders "" (de installer genereert
// dan een wachtwoord; kijk in validatePasswordRef of "" is toegestaan en pas anders de verwijzing aan).
// Het wachtwoord zelf komt NOOIT in de uitkomst. Core.Version is de gekozen versie (nil als leeg).
func wizardConfig(a wizardAnswers) installConfig {
	ip := strings.TrimSpace(a.IP)
	return installConfig{
		Host:    a.Host,
		Storage: a.Storage,
		Bridge:  a.Bridge,
		IP:      ip,
		DHCP:    a.DHCP && ip == "",
		Name:    a.Name,
		Domain:  a.Domain,
		Admin: configAdmin{
			Username:    a.AdminUser,
			PasswordRef: "env:" + wizardPasswordEnv,
		},
		Core: coreFor(a.CoreVersion),
	}
}

// wizardConfigJSON geeft de installConfig als ingesprongen JSON (eindigt met newline)
// zoals formatInstallConfig/`config show` dat in configbestandsformaat doet. Geen geheimen.
func wizardConfigJSON(cfg installConfig) ([]byte, error) {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

// wizardOptions haalt de beschikbare opslag en bridges van de host op via adapters.NewSet
// (kind/scenario uit opts, host-gegevens zoals preflight/plan_host.go dat doet) en geeft de
// namen terug. Fouten worden teruggegeven; de wizard gaat dan door met lege lijsten.
func wizardOptions(ctx context.Context, opts adapters.GlobalOptions, host string) ([]adapters.Storage, []adapters.Bridge, error) {
	kind, err := adapters.ParseAdapterKind(firstNonEmpty(opts.Adapter, os.Getenv(adapters.EnvAdapter)))
	if err != nil {
		return nil, nil, err
	}
	sc, err := adapters.LoadScenarioRef(firstNonEmpty(opts.Scenario, os.Getenv(adapters.EnvScenario)))
	if err != nil {
		return nil, nil, err
	}

	var rc adapters.RealConfig
	if kind != adapters.AdapterFake {
		dbPath, err := state.ResolveDBPath(os.Getenv)
		if err != nil {
			return nil, nil, err
		}
		h, secret, err := loadRegisteredHost(ctx, dbPath, host)
		if err != nil {
			return nil, nil, err
		}
		if h.AuthType != hosts.AuthToken {
			return nil, nil, fmt.Errorf("host %s gebruikt geen API-token", host)
		}
		rc = realConfigFor(h, secret)
	}

	set, err := adapters.NewSet(kind, sc, rc)
	if err != nil {
		return nil, nil, err
	}
	storages, err := set.Proxmox.Storages(ctx)
	if err != nil {
		return nil, nil, err
	}
	bridges, err := set.Proxmox.Bridges(ctx)
	if err != nil {
		return nil, nil, err
	}
	return storages, bridges, nil
}

// readWizardLine leest één regel uit w.in (zonder newline/CR). Bij EOF zonder tekst: io.EOF.
func readWizardLine(w wizardIO) (string, error) {
	line, err := w.in.ReadString('\n')
	if err != nil {
		if err == io.EOF && line == "" {
			return "", io.EOF
		}
		if err != io.EOF {
			return "", err
		}
	}
	line = strings.TrimSuffix(line, "\n")
	line = strings.TrimSuffix(line, "\r")
	return line, nil
}

// readWizardSecret leest een geheim zonder echo. Is w.raw een echte terminal (isTerminalFile, zie
// tty_*.go), zet dan de echo uit rond het lezen en herstel hem daarna; anders (tests) gewoon een regel.
// Het geheim wordt nooit geprint of in een fout opgenomen.
func readWizardSecret(w wizardIO) (string, error) {
	f, ok := w.raw.(*os.File)
	if !ok || !isTerminalFile(f) {
		return readWizardLine(w)
	}
	restore, err := echoOff(f)
	if err != nil {
		return "", errors.New("geheim lezen: echo kan niet worden uitgezet")
	}
	defer restore()
	return readWizardLine(w)
}

// sttyRun voert stty uit op de terminal f en geeft de getrimde uitvoer terug.
func sttyRun(f *os.File, args ...string) (string, error) {
	cmd := exec.Command("stty", args...)
	cmd.Stdin = f
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

// askWizardChoice toont vraag (met opties genummerd en de standaard tussen haken), leest een antwoord en
// herhaalt bij ongeldige invoer tot 3 keer; daarna een fout. Gebruikt pickOption.
// Bij ongeldige invoer met opties noemt de melding de beschikbare opties.
func askWizardChoice(w wizardIO, question string, options []string, def string) (string, error) {
	const maxAttempts = 3

	var prompt strings.Builder
	prompt.WriteString(question + "\n")
	for i, o := range options {
		prompt.WriteString(fmt.Sprintf("  %d) %s\n", i+1, o))
	}
	if def != "" {
		prompt.WriteString(fmt.Sprintf("Keuze [%s]: ", def))
	} else {
		prompt.WriteString("Keuze: ")
	}

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if code := w.out.text(prompt.String()); code != exitOK {
			return "", errors.New("keuzevraag kan niet worden getoond")
		}

		line, err := readWizardLine(w)
		if err != nil {
			return "", err
		}

		value, ok := pickOption(line, options, def)
		if ok {
			return value, nil
		}

		if attempt < maxAttempts {
			msg := "Ongeldige keuze. Kies een nummer of een naam uit de lijst."
			if len(options) > 0 {
				msg = fmt.Sprintf("'%s' bestaat niet. Beschikbaar: %s.", strings.TrimSpace(line), strings.Join(options, ", "))
			}
			if code := w.out.text(msg + "\n"); code != exitOK {
				return "", errors.New("keuzevraag kan niet worden getoond")
			}
		}
	}

	return "", errors.New("geen geldige keuze na 3 pogingen")
}

// wizardIsReal is waar als de gekozen adapter niet de nepadapter is (opts of omgeving; standaard echt).
func wizardIsReal(opts adapters.GlobalOptions) bool {
	kind, err := adapters.ParseAdapterKind(firstNonEmpty(opts.Adapter, os.Getenv(adapters.EnvAdapter)))
	return err == nil && kind != adapters.AdapterFake
}

// realWizardOptions haalt opslag en bridges op via de verbinding van de wizard (node al gekozen).
func realWizardOptions(ctx context.Context, c wizardConn) ([]adapters.Storage, []adapters.Bridge, error) {
	storages, err := c.pm.Storages(ctx)
	if err != nil {
		return nil, nil, err
	}
	bridges, err := c.pm.Bridges(ctx)
	if err != nil {
		return nil, nil, err
	}
	return storages, bridges, nil
}

// gatherWizardAnswers doet de vragen in vaste volgorde, elk één regel invoer:
// (alleen echte adapter: eerst askWizardConnection: adres, poort, token-id, geheim, node-keuze),
// 1 host (nepadapter: default uit hosts; echte adapter: de gekozen node, geen vraag),
// dan opslag/bridge (nep: wizardOptions + wizardDefaults; echt: realWizardOptions + proposeStorage/proposeBridge;
// geen geschikte opslag: errWizardNoStorage), 2 opslag, 3 bridge, daarna (alleen bij meer dan één
// beschikbare Core-versie, zie wizardVersions) de versie, 4 netwerk, 5 naam, 6 domein, 7 gebruikersnaam
// van de eerste beheerder in Fosyx Core, 8 wachtwoord van die beheerder (leeg = laat genereren).
func gatherWizardAnswers(ctx context.Context, w wizardIO, opts adapters.GlobalOptions) (wizardAnswers, error) {
	const maxAttempts = 3

	real := wizardIsReal(opts)
	var hostNames []string
	if !real {
		if dbPath, err := state.ResolveDBPath(os.Getenv); err == nil {
			if repo, closeDB, err := openHostRepo(dbPath); err == nil {
				if items, err := repo.List(ctx); err == nil {
					for _, h := range items {
						hostNames = append(hostNames, h.Name)
					}
				}
				closeDB()
			}
		}
	}
	hostDef := wizardDefaults(nil, nil, hostNames).Host

	ask := func() (wizardAnswers, error) {
		var conn *wizardConn
		var host string
		var storages []adapters.Storage
		var bridges []adapters.Bridge
		var err error
		var d wizardAnswers
		if real {
			c, err := askWizardConnection(ctx, w)
			if err != nil {
				return wizardAnswers{}, err
			}
			conn, host = &c, c.Node
			if storages, bridges, err = realWizardOptions(ctx, c); err != nil {
				return wizardAnswers{}, errors.New(wizardConnMessage(err, c))
			}
			d = wizardDefaults(nil, nil, nil)
			var ok bool
			if d.Storage, ok = proposeStorage(storages); !ok {
				return wizardAnswers{}, errWizardNoStorage
			}
			d.Bridge = proposeBridge(bridges)
		} else {
			if host, err = askWizardChoice(w, "Host:", hostNames, hostDef); err != nil {
				return wizardAnswers{}, err
			}
			storages, bridges, err = wizardOptions(ctx, opts, host)
			if err != nil {
				storages, bridges = nil, nil
			}
			d = wizardDefaults(storages, bridges, hostNames)
		}

		storageNames := make([]string, 0, len(storages))
		for _, s := range storages {
			storageNames = append(storageNames, s.Name)
		}
		bridgeNames := make([]string, 0, len(bridges))
		for _, b := range bridges {
			bridgeNames = append(bridgeNames, b.Name)
		}

		a := wizardAnswers{
			Host:      host,
			DHCP:      true,
			Name:      d.Name,
			Domain:    d.Domain,
			AdminUser: d.AdminUser,
			Conn:      conn,
		}
		if a.Name == "" {
			a.Name, a.Domain, a.AdminUser = wizardDefaultName, wizardDefaultDomain, wizardDefaultAdmin
		}
		d.Name, d.Domain, d.AdminUser = a.Name, a.Domain, a.AdminUser

		if a.Storage, err = askWizardChoice(w, "Opslag (voor de container):", storageNames, d.Storage); err != nil {
			return wizardAnswers{}, err
		}
		if a.Bridge, err = askWizardChoice(w, "Netwerkbridge:", bridgeNames, d.Bridge); err != nil {
			return wizardAnswers{}, err
		}
		if versions := wizardVersions(ctx, opts); len(versions) > 1 {
			if a.CoreVersion, err = askWizardChoice(w, "Versie:", versions, versions[0]); err != nil {
				return wizardAnswers{}, err
			}
		}

		netLine, err := askWizardText(w, "Netwerk: 'dhcp' of IP/CIDR", "dhcp")
		if err != nil {
			return wizardAnswers{}, err
		}
		if strings.EqualFold(netLine, "dhcp") {
			a.DHCP = true
		} else {
			a.DHCP = false
			a.IP = netLine
		}

		if a.Name, err = askWizardText(w, "Naam", d.Name); err != nil {
			return wizardAnswers{}, err
		}
		if a.Domain, err = askWizardText(w, "Domein", d.Domain); err != nil {
			return wizardAnswers{}, err
		}
		if a.AdminUser, err = askWizardText(w, "Gebruikersnaam van de eerste beheerder in Fosyx Core (niet je Proxmox-gebruiker)", d.AdminUser); err != nil {
			return wizardAnswers{}, err
		}

		if err := wizardPrompt(w, "Wachtwoord van die beheerder in Fosyx Core (leeg = laat genereren): "); err != nil {
			return wizardAnswers{}, err
		}
		secret, err := readWizardSecret(w)
		if err != nil {
			return wizardAnswers{}, err
		}
		a.AdminPassword = secret
		return a, nil
	}

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		a, err := ask()
		if err != nil {
			return wizardAnswers{}, err
		}

		issue := validateInstallConfig(wizardConfig(a))
		if issue == nil {
			if a.AdminPassword != "" {
				if err := os.Setenv(wizardPasswordEnv, a.AdminPassword); err != nil {
					return wizardAnswers{}, errors.New("wachtwoord kan niet worden doorgegeven")
				}
			}
			return a, nil
		}

		message := w.out.msg[issue.key]
		if issue.field != "" {
			message = fmt.Sprintf(message, issue.field)
		}
		if attempt < maxAttempts {
			message += "\n" + w.out.msg["wizardInvalid"]
		}
		if err := wizardPrompt(w, message+"\n"); err != nil {
			return wizardAnswers{}, err
		}
	}

	return wizardAnswers{}, errors.New("configuratie ongeldig na 3 pogingen")
}

// wizardPrompt toont een vraagtekst; geeft een fout als de uitvoer mislukt.
func wizardPrompt(w wizardIO, text string) error {
	if code := w.out.text(text); code != exitOK {
		return errors.New("vraag kan niet worden getoond")
	}
	return nil
}

// askWizardText toont een vraag met de standaard tussen haken en leest één regel.
// Leeg (na trimmen) geeft def terug.
func askWizardText(w wizardIO, question, def string) (string, error) {
	prompt := question
	if def != "" {
		prompt += " [" + def + "]"
	}
	if err := wizardPrompt(w, prompt+": "); err != nil {
		return "", err
	}
	line, err := readWizardLine(w)
	if err != nil {
		return "", err
	}
	value := strings.TrimSpace(line)
	if value == "" {
		return def, nil
	}
	return value, nil
}

// finishWizard doet de rest na de antwoorden:
// 1 vraag "configuratie opslaan?" -> pad (leeg = niet opslaan; bestand 0600 via wizardConfigJSON, melding met pad),
// 2 schrijf de config naar een tijdelijk bestand (os.MkdirTemp, daarna opruimen) en toon het overzicht door
//
//	runInstallDryRun aan te roepen (args --dry-run --config <tmp> + wizardRealArgs bij de echte adapter),
//
// 3 vraag "doorgaan? [j/N]" (parseYesNo, standaard nee): bij nee: melding "Er is niets veranderd." en return exitOK,
// 4 bij ja: dispatchInstall met args --config <tmp> --yes (+ wizardRealArgs), exitcode doorgeven.
// Bij de echte adapter is het tokengeheim a.Conn.Secret (anders de secret-parameter); het gaat alleen als
// secret-parameter mee, nooit in bestand of uitvoer.
func finishWizard(cmd command, w wizardIO, a wizardAnswers, opts adapters.GlobalOptions, secret string) int {
	cfg := wizardConfig(a)
	data, err := wizardConfigJSON(cfg)
	if err != nil {
		return w.out.failure(exitFailure, "configuratie kan niet worden samengesteld")
	}
	var extra []string
	if a.Conn != nil {
		secret = a.Conn.Secret
		extra = wizardRealArgs(*a.Conn)
		w.out.redact.Add(secret)
	}

	// Het wachtwoord zit nooit in cfg; het bestand krijgt altijd de rechten 0600.
	writeFile := func(path string) error {
		if err := os.WriteFile(path, data, 0o600); err != nil {
			return err
		}
		return os.Chmod(path, 0o600)
	}

	fail := func(err error) int {
		if errors.Is(err, io.EOF) {
			return w.out.failure(exitUsage, w.out.msg["wizardAborted"])
		}
		return w.out.failure(exitFailure, err.Error())
	}

	if err := wizardPrompt(w, w.out.msg["wizardAskSave"]); err != nil {
		return fail(err)
	}
	line, err := readWizardLine(w)
	if err != nil {
		return fail(err)
	}
	if savePath := strings.TrimSpace(line); savePath != "" {
		if err := writeFile(savePath); err != nil {
			return w.out.failure(exitFailure, "configuratie kan niet worden opgeslagen: "+err.Error())
		}
		if code := w.out.text(fmt.Sprintf(w.out.msg["wizardSaved"], savePath) + "\n"); code != exitOK {
			return code
		}
	}

	dir, err := os.MkdirTemp("", "app-wizard-")
	if err != nil {
		return w.out.failure(exitFailure, "tijdelijke map kan niet worden aangemaakt")
	}
	defer os.RemoveAll(dir)
	tmp := filepath.Join(dir, "install.json")
	if err := writeFile(tmp); err != nil {
		return w.out.failure(exitFailure, "tijdelijk configuratiebestand kan niet worden geschreven")
	}

	dry := append([]string{"--dry-run", "--config", tmp}, extra...)
	if code := runInstallDryRun(cmd, dry, opts, w.raw, secret, w.out); code != exitOK {
		return code
	}

	if err := wizardPrompt(w, w.out.msg["wizardAskGo"]); err != nil {
		return fail(err)
	}
	line, err = readWizardLine(w)
	if err != nil {
		return fail(err)
	}
	// Ongeldige invoer telt als nee (veilige standaard).
	if yes, _ := parseYesNo(line, false); !yes {
		return w.out.text(w.out.msg["wizardNothing"] + "\n")
	}

	return dispatchInstall(cmd, append([]string{"--config", tmp, "--yes"}, extra...), opts, w.raw, secret, w.out)
}

var _ = io.EOF
