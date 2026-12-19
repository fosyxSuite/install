package cli

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/installer"
	"fosyxinstaller/features/state"
	"fosyxinstaller/platform"
)

// exitInterrupted is de exitcode na Ctrl-C (conventie: 128 + SIGINT).
const exitInterrupted = 130

// automationHint wijst bij een ontbrekende configuratie naar de vlaggen voor automatisering.
const automationHint = "(automation: --yes | --non-interactive)"

// isTerminalFile bepaalt of een bestand een echte terminal is (isatty-ioctl, zie tty_*.go).
// Tests vervangen hem.
var isTerminalFile = ttyFile

// installArgs bundelt de vlaggen van `app install`. coreVersion is --core-version;
// bundle is de interne vlag --offline-bundle (gezet door runOfflineInstall); rf zijn de
// vlaggen voor de echte adapter (--address, --port, --ssh-*).
type installArgs struct {
	flags                 *flag.FlagSet
	path                  *string
	values                *installConfig
	yes, restart, nonInt  *bool
	tokenID, node, certFP *string
	coreVersion, bundle   *string
	rf                    realFlags
}

// stateStore is de geopende lokale database met de installatiestatus.
type stateStore struct {
	repo *state.Repository
	dir  string // map van de database; hier staat ook fake-host.json
	db   *sql.DB
}

// installRun bundelt alles wat één `app install` nodig heeft.
type installRun struct {
	out      output
	asJSON   bool
	cfg      installConfig
	spec     adapters.LXCSpec
	kind     string
	scenario string
	real     adapters.RealConfig
	ro       realOpts // SSH-doel voor de echte adapter (zie install_real_flags.go)
	st       stateStore
	prev     state.InstallRun // leeg als er geen eerdere installatie voor deze host is
	bundle   string           // pad van de offline-bundel ("" = online)
	art      realArtifacts    // pakketten voor de echte adapter (gezet door prepareReal)

	// Automatische flow (zie install_auto.go).
	auto        bool                  // de installer kiest zelf (nepadapter, config mist storage/bridge/name)
	saveCfg     installConfig         // de configuratie zoals gegeven; die wordt bewaard
	choice      *installer.AutoChoice // de gemaakte keuzes (bij een volledige config op de nepadapter alleen voor --json)
	tmplPresent bool                  // het template staat al op de gekozen opslag
	fresh       bool                  // verse run (of opnieuw beginnen): toon de keuzeregel
}

// installReport is de JSON-uitvoer van `app install --json`: het RunResult (steps,
// failed_step, rolled_back, interrupted) plus "status" (ok, failed, interrupted),
// "stappen" (kopie van steps, elke stap met status), "url" (alleen bij succes) en bij een
// fout "fout" (code, stap, oorzaak, volgende_stap) en, als het terugdraaien mislukte, het
// aparte veld "terugdraai_waarschuwing" (kop en acties). Daarnaast blijven de leesbare
// teksten error en rollback_warning staan. Alles is al gemaskeerd. Op de nepadapter
// komen de gekozen waarden erbij: node, storage, bridge, vmid, name, template, ipv4,
// ipv6, ip_mode en "container-id" (gelijk aan vmid). "host_registered" staat er als de stap
// register-host bestaat (ook als false); "host_registration" alleen als de host
// geregistreerd is. Het token staat er nooit in.
type installReport struct {
	installer.RunResult
	*installer.AutoChoice
	ContainerID            int                    `json:"container-id,omitempty"`
	Status                 string                 `json:"status"`
	Stappen                []installer.StepResult `json:"stappen"`
	URL                    string                 `json:"url,omitempty"`
	HostRegistered         *bool                  `json:"host_registered,omitempty"`
	HostRegistration       *hostRegistration      `json:"host_registration,omitempty"`
	Fout                   *failureReport         `json:"fout,omitempty"`
	TerugdraaiWaarschuwing *rollbackReport        `json:"terugdraai_waarschuwing,omitempty"`
	Error                  string                 `json:"error,omitempty"`
	RollbackWarning        string                 `json:"rollback_warning,omitempty"`
}

// runInstall voert `app install` uit. Zonder eerdere installatie is --config nodig
// (anders exitcode 2 met uitleg); een eerste installatie vraagt --yes of --non-interactive,
// of een terminal (anders exitcode 2, er wordt niets gedaan en niets gevraagd). Met een
// eerdere installatie vervolgt het bij de eerste niet-geslaagde stap of controleert
// het een voltooide installatie, met de bewaarde configuratie. --restart ruimt eerst
// op wat de vorige poging maakte, na bevestiging (--yes of 'j' in een terminal).
// --non-interactive geldt als --yes en vraagt nooit iets.
// --core-version kiest de Core-versie en wint van core.version in het configbestand.
// --address/--port wijzen de Proxmox-API aan. Bij de nepadapter valt het adres terug op het
// host-veld uit de configuratie; bij de echte adapter is een expliciet --address verplicht.
// Bij de nepadapter zijn storage, bridge en name in de configuratie optioneel: de
// installer kiest ze dan zelf uit de nephost (zie install_auto.go). Een opgegeven opslag
// of bridge die op de nephost niet bestaat geeft exitcode 1 (zie install_given.go).
func runInstall(cmd command, args []string, opts adapters.GlobalOptions, stdin io.Reader, secret string, out output) int {
	a, code, ok := parseInstallArgs(cmd, args, out)
	if !ok {
		return code
	}
	st, err := openStateStore()
	if err != nil {
		return out.failure(exitFailure, out.msg["installState"]+" "+err.Error())
	}
	defer st.db.Close()
	prev, found, err := st.repo.Latest(context.Background())
	if err != nil {
		return out.failure(exitFailure, out.msg["installState"]+" "+err.Error())
	}
	adapter := firstNonEmpty(firstNonEmpty(opts.Adapter, os.Getenv(adapters.EnvAdapter)), prev.Adapter)
	scenario := firstNonEmpty(opts.Scenario, os.Getenv(adapters.EnvScenario))
	if adapter == "" && scenario != "" {
		adapter = adapters.AdapterFake // een scenario bestaat alleen voor de nep-adapter
	}
	kind, err := adapters.ParseAdapterKind(adapter)
	if err != nil {
		return out.adapterError(err)
	}
	cfg, code, ok := installConfigFor(cmd, a, prev, found, stdin, out, kind == adapters.AdapterFake)
	if !ok {
		return code
	}
	cfg = withCoreVersion(cfg, *a.coreVersion)
	out.redact.Add(configSecrets(cfg, os.Getenv, os.ReadFile)...)

	hasPrev := found && prev.Host == cfg.Host
	if !hasPrev {
		prev = state.InstallRun{}
	}
	spec := buildLXCSpec(cfg)
	mode, code, ok := resolveInstallMode(hasPrev, a, stdin, spec, out)
	if !ok {
		return code
	}

	fallbackHost := cfg.Host
	if kind != adapters.AdapterFake {
		fallbackHost = "" // echte adapter: alleen een expliciet --address telt
	}
	ro, err := a.rf.resolve(os.Getenv, os.ReadFile, fallbackHost)
	if err != nil {
		return out.failure(exitFailure, out.redact.Redact(err.Error()))
	}
	run := &installRun{
		out: out, asJSON: opts.JSON, cfg: cfg, spec: spec, kind: kind, scenario: scenario, st: st, prev: prev,
		bundle: *a.bundle, ro: ro,
		real: adapters.RealConfig{Address: ro.Address, Node: *a.node, TokenID: *a.tokenID, Secret: secret, CertFingerprint: *a.certFP},
		auto: autoWanted(kind, cfg), saveCfg: cfg, fresh: mode == modeFresh || mode == modeRestart,
	}
	// Ctrl-C (of SIGTERM) stopt netjes tussen twee stappen; de toestand is dan bewaard.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return run.execute(ctx, mode)
}

func parseInstallArgs(cmd command, args []string, out output) (installArgs, int, bool) {
	flags, path, values := configFlags(cmd.name)
	a := installArgs{
		flags: flags, path: path, values: values,
		yes:         flags.Bool("yes", false, ""),
		restart:     flags.Bool("restart", false, ""),
		nonInt:      flags.Bool("non-interactive", false, ""),
		tokenID:     flags.String("token-id", "", ""),
		node:        flags.String("node", "pve", ""),
		certFP:      flags.String("cert-fingerprint", "", ""),
		coreVersion: flags.String("core-version", "", ""),
		bundle:      flags.String("offline-bundle", "", ""),
		rf:          addRealFlags(flags),
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return a, out.text(commandHelp(cmd, out.msg)), false
		}
		return a, out.failure(exitUsage, out.msg["configFlagError"]+"\n"+commandHelp(cmd, out.msg)), false
	}
	if *a.nonInt {
		*a.yes = true // niet-interactief: nooit vragen, dus bevestigd
	}
	return a, exitOK, true
}

// installConfigFor geeft de configuratie uit --config, of anders die van de vorige run.
// Zonder beide: de melding installNeedsConfig plus automationHint met exitcode 2 (geen helptekst).
// auto: storage, bridge en name zijn dan optioneel (zie loadInstallConfig).
func installConfigFor(cmd command, a installArgs, prev state.InstallRun, found bool, stdin io.Reader, out output, auto bool) (installConfig, int, bool) {
	if *a.path != "" {
		return loadInstallConfig(cmd, a.flags, *a.path, a.values, stdin, out, auto)
	}
	var cfg installConfig
	if !found || json.Unmarshal([]byte(prev.Config), &cfg) != nil {
		return cfg, out.failure(exitUsage, out.msg["installNeedsConfig"]+" "+automationHint), false
	}
	return cfg, exitOK, true
}

// resolveInstallMode past chooseInstallMode toe. Een eerste installatie zonder --yes
// (modeNeedsYes) start alleen als stdin een echte terminal is (modeFresh); anders is het
// exitcode 2 met installNeedsYes plus automationHint, zonder iets te doen of te vragen.
// --restart zonder bevestiging geeft exitcode 1.
func resolveInstallMode(hasPrev bool, a installArgs, stdin io.Reader, spec adapters.LXCSpec, out output) (string, int, bool) {
	mode := chooseInstallMode(hasPrev, *a.restart, *a.yes)
	switch mode {
	case modeNeedsYes:
		if !isTerminal(stdin) {
			return "", out.failure(exitUsage, out.msg["installNeedsYes"]+" "+automationHint), false
		}
		return modeFresh, exitOK, true
	case modeConfirmRestart:
		if !confirmRestart(stdin, spec, out) {
			return "", out.failure(exitFailure, out.msg["restartNeedsYes"]), false
		}
		return modeRestart, exitOK, true
	}
	return mode, exitOK, true
}

// confirmRestart vraagt alleen om bevestiging als stdin een terminal is.
func confirmRestart(stdin io.Reader, spec adapters.LXCSpec, out output) bool {
	if !isTerminal(stdin) {
		return false
	}
	fmt.Fprintf(out.stderr, out.msg["restartPrompt"], spec.VMID, spec.Hostname)
	line, _ := bufio.NewReader(stdin).ReadString('\n')
	switch strings.ToLower(strings.TrimSpace(line)) {
	case "ja", "j", "yes", "y":
		return true
	}
	return false
}

// isTerminal is waar als r een *os.File is dat een echte terminal is. Een tekenapparaat
// als /dev/null, een pipe of een gewoon bestand is geen terminal.
func isTerminal(r io.Reader) bool {
	f, ok := r.(*os.File)
	return ok && isTerminalFile(f)
}

// openStateStore opent DATA_DIR/app.db (een gezette DATA_DIR wint van DB_DSN).
func openStateStore() (stateStore, error) {
	path, err := state.ResolveLogDBPath(os.Getenv)
	if err != nil {
		return stateStore{}, err
	}
	db, err := platform.OpenDB("sqlite:" + path)
	if err != nil {
		return stateStore{}, fmt.Errorf("database openen is mislukt: %w", err)
	}
	if err := platform.Migrate(db); err != nil {
		db.Close()
		return stateStore{}, fmt.Errorf("database bijwerken is mislukt: %w", err)
	}
	return stateStore{repo: state.NewRepository(db), dir: filepath.Dir(path), db: db}, nil
}

// execute bouwt de adapters en stappen, ruimt bij --restart eerst op, en hervat.
// Op de nepadapter controleert hij eerst dat de opgegeven opslag en bridge bestaan
// (checkGiven). In de automatische flow (r.auto) kiest hij daarna node, opslag, bridge, ID, naam en
// template uit de nephost (autoPrepare); lukt dat niet, dan exitcode 1 zonder dat er
// iets is aangemaakt. Een fout in een stap draait dan altijd terug wat deze run maakte.
// Staat in het scenario RollbackOnFailure, of mislukt de stap 'core', dan draait het na
// een fout (niet bij een onderbreking) alles terug wat deze run maakte; mislukt dat, dan
// volgt een aparte waarschuwing. Een mislukte stap 'register-host' draait nooit terug
// (zie rollbackWanted): Core blijft draaien.
// Het logboek (logregels) krijgt per stap een startregel en na afloop de uitkomst.
// Op de echte adapter loopt eerst prepareReal (controle vooraf: host, versie, bundel; een
// fout geeft exitcode 1 zonder dat er iets op de host verandert).
// De stap 'database' wordt met withDatabase aangesloten, de stap 'core' met withCore.
// De echte adapter zonder verbindingsgegevens geeft exitcode 2 (verkeerd gebruik).
func (r *installRun) execute(ctx context.Context, mode string) int {
	sc, err := adapters.LoadScenarioRef(r.scenario)
	if err != nil {
		return r.out.adapterError(err)
	}
	r.real.FakeStatePath = filepath.Join(r.st.dir, adapters.FakeHostFile)
	set, err := adapters.NewSetSSH(r.kind, sc, r.real, r.ro.SSH)
	if err != nil {
		if errors.Is(err, adapters.ErrUsage) {
			return r.realUsageFailure(adapters.FriendlyError(err))
		}
		return r.out.adapterError(err)
	}
	if r.kind != adapters.AdapterFake {
		if err := r.prepareReal(ctx, set.Proxmox); err != nil {
			return r.out.failure(exitFailure, r.out.redact.Redact(err.Error()))
		}
	}
	if err := r.checkGiven(ctx, set.Proxmox); err != nil {
		return r.out.failure(exitFailure, r.out.redact.Redact(err.Error()))
	}
	if r.auto {
		if err := r.autoPrepare(ctx, set.Proxmox); err != nil {
			return r.out.failure(exitFailure, r.out.redact.Redact(err.Error()))
		}
		setAutoMessages(r.out.msg, *r.choice, r.tmplPresent, r.fresh)
	}
	steps := installer.NewInstallSteps(set.Proxmox, r.spec)
	steps, err = r.withDatabase(steps, set.Proxmox, sc.Name)
	if err != nil {
		return r.out.failure(exitFailure, r.out.msg["installState"]+" "+r.out.redact.Redact(err.Error()))
	}
	steps, err = r.withCore(steps, sc.Name)
	if err != nil {
		return r.out.failure(exitFailure, r.out.redact.Redact(err.Error()))
	}
	steps = r.withAutoSteps(steps, set.Proxmox)
	priors := priorsFromRows(r.prev.Steps)
	if mode == modeRestart {
		if code, ok := r.undoPrevious(ctx, steps, priors); !ok {
			return code
		}
		priors = nil
	}
	sink := r.logSink(ctx)
	saveRunning := func(p []installer.Prior) { _ = r.save(ctx, p, "running", nil) }
	res, priors := installer.Resume(ctx, steps, installer.Options{
		Prior:   priors,
		OnStep:  saveRunning,
		OnStart: installer.LogStarts(sink, saveRunning),
		Now:     time.Now,
	})
	rollback := rollbackWanted(sc, res.FailedStep, r.auto)
	if rollback && res.Err != nil && !res.Interrupted {
		res, priors = rollBackFailedRun(ctx, steps, res, priors)
	}
	if err := r.save(ctx, priors, installer.RunState(res), &res); err != nil {
		return r.out.failure(exitFailure, r.out.msg["installState"]+" "+err.Error())
	}
	installer.LogResult(sink, redactRunResult(res, r.out.redact.Redact))
	return reportInstall(res, r.spec, coreURL(r.cfg), r.asJSON, r.out, r.choice)
}

// rollBackFailedRun draait na een mislukte run alles terug wat de priors als gemaakt
// kennen (omgekeerde volgorde) en verwerkt de uitkomst in het resultaat en de priors.
func rollBackFailedRun(ctx context.Context, steps []installer.Step, res installer.RunResult, priors []installer.Prior) (installer.RunResult, []installer.Prior) {
	undone := installer.UndoPrevious(ctx, steps, priors)
	return installer.ApplyRollback(res, undone), installer.ClearRolledBack(priors, undone)
}

// undoPrevious ruimt op wat de vorige poging maakte. Mislukt dat, dan volgt een aparte waarschuwing.
func (r *installRun) undoPrevious(ctx context.Context, steps []installer.Step, priors []installer.Prior) (int, bool) {
	undone := installer.UndoPrevious(ctx, steps, priors)
	warning := formatRollbackWarning(installer.RunResult{Steps: undone}, r.spec.VMID, r.spec.Hostname, r.out.msg)
	if warning == "" {
		return exitOK, true
	}
	return r.out.failure(exitFailure, r.out.msg["restartFailed"]+"\n\n"+warning), false
}

// save bewaart de toestand, ook als ctx al geannuleerd is. In de automatische flow
// bewaart hij de configuratie zoals gegeven (r.saveCfg), zodat een volgende run
// opnieuw dezelfde automatische keuzes maakt.
func (r *installRun) save(ctx context.Context, priors []installer.Prior, runState string, res *installer.RunResult) error {
	cfg := r.cfg
	if r.auto {
		cfg = r.saveCfg
	}
	cfgJSON, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	id, err := r.st.repo.Save(context.WithoutCancel(ctx), state.InstallRun{
		ID: r.prev.ID, Host: cfg.Host, VMID: r.spec.VMID, Adapter: r.kind,
		Config: string(cfgJSON), State: runState, Steps: stepRows(priors, res, r.out.redact.Redact),
	})
	if err == nil {
		r.prev.ID = id
	}
	return err
}

// stepRows zet priors om naar opslagrijen, inclusief Started en Finished. Met een
// resultaat (res != nil) krijgt elke stap de fout en de status van zijn StepResult
// (zie rowStatus); zonder resultaat is Status "running" voor een prior met Running
// en anders leeg (de opslag leidt haar dan af).
func stepRows(priors []installer.Prior, res *installer.RunResult, redact func(string) string) []state.StepRow {
	rows := make([]state.StepRow, 0, len(priors))
	for _, p := range priors {
		row := state.StepRow{Name: p.Name, Done: p.Done, Made: p.Created.Made, VMID: p.Created.VMID,
			Started: p.Started, Finished: p.Finished}
		if p.Running && res == nil {
			row.Status = state.StatusRunning
		}
		if res != nil {
			for _, s := range res.Steps {
				if s.Name == p.Name {
					row.Error = redact(s.Error)
					row.Status = rowStatus(s.Status)
				}
			}
		}
		rows = append(rows, row)
	}
	return rows
}

// rowStatus zet een installer-status om naar een opslagstatus: already_done wordt
// done; de rest (done, failed, rolled_back, rollback_failed, skipped) blijft gelijk.
func rowStatus(status string) string {
	if status == installer.StatusAlreadyDone {
		return state.StatusDone
	}
	return status
}

func priorsFromRows(rows []state.StepRow) []installer.Prior {
	priors := make([]installer.Prior, 0, len(rows))
	for _, row := range rows {
		priors = append(priors, installer.Prior{
			Name: row.Name, Done: row.Done, Created: installer.Created{VMID: row.VMID, Made: row.Made},
			Started: row.Started, Finished: row.Finished,
		})
	}
	return priors
}

// installProblem geeft de foutmelding (stap, oorzaak, wat nu; bij een onderbreking de
// onderbrekingsmelding; bij succes "") en de aparte terugdraai-waarschuwing ("" als het
// terugdraaien niet mislukte). res moet al gemaskeerd zijn.
func installProblem(res installer.RunResult, spec adapters.LXCSpec, out output) (string, string) {
	warning := formatRollbackWarning(res, spec.VMID, spec.Hostname, out.msg)
	switch {
	case res.Interrupted:
		return out.msg["installInterrupted"], warning
	case res.Err != nil:
		return strings.TrimRight(formatInstallFailure(res, spec.VMID, spec.Hostname, out.msg), "\n"), warning
	}
	return "", warning
}

// reportInstall toont het resultaat. Zonder --json: bij succes stdout (stappen, melding
// en URL); bij een fout stderr (exitcode 1, stdout leeg), bij een onderbreking stderr
// (exitcode 130), en alleen als het terugdraaien mislukte, na een lege regel, een aparte
// waarschuwing. In de automatische flow (auto != nil) staat bij een fout na de melding
// per teruggedraaide stap een regel (rolledBackLines). Met --json gaat precies één
// installReport naar stdout (status, stappen, steps, url, host_registered,
// host_registration, fout met code en
// volgende_stap, terugdraai_waarschuwing, error, rollback_warning en bij auto de gekozen
// waarden) en blijft stderr leeg, ook bij een fout of onderbreking; de exitcode is 0, 1 of 130.
func reportInstall(res installer.RunResult, spec adapters.LXCSpec, url string, asJSON bool, out output, auto *installer.AutoChoice) int {
	res = redactRunResult(res, out.redact.Redact)
	problem, warning := installProblem(res, spec, out)
	if asJSON {
		report := installReport{
			RunResult:              res,
			AutoChoice:             auto,
			Status:                 reportStatus(res),
			Stappen:                res.Steps,
			URL:                    reportURL(res, url),
			Fout:                   redactFailureReport(failureReportFor(res, spec.VMID, spec.Hostname, out.msg), out.redact.Redact),
			TerugdraaiWaarschuwing: redactRollbackReport(rollbackReportFor(res, spec.VMID, spec.Hostname, out.msg), out.redact.Redact),
			Error:                  out.redact.Redact(problem),
			RollbackWarning:        out.redact.Redact(warning),
		}
		if registered, present := installer.HostRegistered(res); present {
			report.HostRegistered = &registered
			report.HostRegistration = hostRegistrationFor(registered, out.msg)
		}
		if auto != nil {
			report.ContainerID = auto.VMID
		}
		if code := out.json(report); code != exitOK {
			return code
		}
		switch {
		case res.Interrupted:
			return exitInterrupted
		case res.Err != nil:
			return exitFailure
		}
		return exitOK
	}
	if res.Err == nil && !res.Interrupted {
		return out.text(out.redact.Redact(formatInstallSuccess(res, spec.VMID, spec.Hostname, url, out.msg)))
	}
	text := problem
	if auto != nil {
		text += rolledBackLines(res, out.msg)
	}
	if warning != "" {
		text += "\n\n" + warning
	}
	if res.Interrupted {
		return out.failure(exitInterrupted, text)
	}
	return out.failure(exitFailure, text)
}

// reportStatus is de waarde van het JSON-veld "status": ok, failed of interrupted.
func reportStatus(res installer.RunResult) string {
	switch {
	case res.Interrupted:
		return "interrupted"
	case res.Err != nil:
		return "failed"
	}
	return "ok"
}

// reportURL geeft de URL alleen bij een geslaagde run.
func reportURL(res installer.RunResult, url string) string {
	if res.Err != nil || res.Interrupted {
		return ""
	}
	return url
}

// redactRunResult maskeert de foutteksten in een kopie van het resultaat.
func redactRunResult(res installer.RunResult, redact func(string) string) installer.RunResult {
	steps := slices.Clone(res.Steps)
	for i, step := range steps {
		step.Error = redact(step.Error)
		step.RollbackError = redact(step.RollbackError)
		steps[i] = step
	}
	res.Steps = steps
	return res
}
