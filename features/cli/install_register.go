package cli

import (
	"bytes"
	"context"
	"errors"
	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/installer"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// fakeCoreHostsEnv kiest het scenario van adapters.FakeRegistry op de nepadapter
// ("ok", "token-faalt", "registratie-faalt", "ce-limiet", "token-bestaat",
// "niet-verbonden"). De stap 'host registreren' is op de nepadapter altijd aanwezig;
// leeg betekent "ok".
const fakeCoreHostsEnv = "FOSYX_FAKE_CORE_HOSTS"

// fakeHostAddress is het hostadres op de nepadapter als cfg.Host geen IPv4 is.
const fakeHostAddress = "192.168.1.10"

// hostRegistration is het JSON-object host_registration (nooit een tokenwaarde).
type hostRegistration struct {
	TokenID    string   `json:"token_id"`
	Privsep    bool     `json:"privsep"`
	Role       string   `json:"role"`
	Privileges []string `json:"privileges"`
	Address    string   `json:"address"`
	Port       int      `json:"port"`
}

// hostRegistrationFor geeft het object voor de JSON-uitvoer, of nil als de host niet
// geregistreerd is.
func hostRegistrationFor(registered bool, msg messages) *hostRegistration {
	if !registered {
		return nil
	}
	return &hostRegistration{
		TokenID:    adapters.CoreTokenID,
		Privsep:    true,
		Role:       adapters.CoreRole,
		Privileges: append([]string{}, adapters.CoreTokenPrivileges...),
		Address:    msg["hostAddress"],
		Port:       adapters.CoreHostPort,
	}
}

// registerSteps geeft de stap(pen) die na core (en health) komen: één stap
// installer.NewRegisterHostStep. Op de nepadapter altijd, met een FakeRegistry in
// <datamap>/fake-core-hosts.json; op de echte adapter met pveum (zonder shell).
// Het token staat nooit in argumenten. Na een geslaagde registratie zet de stap het
// lokale hostregister op 'verbonden' (zie withLocalRegister).
func (r *installRun) registerSteps(core adapters.Core, user, password string) ([]installer.Step, error) {
	english := isEnglish(r.out.msg)
	text := func(nl, en string) string {
		if english {
			return en
		}
		return nl
	}
	r.out.msg["step.register-host"] = text("host registreren", "register host")
	r.out.msg["stepDone.register-host"] = text("aangemaakt", "created")
	r.out.msg["stepSkipped.register-host"] = text("overgeslagen", "skipped")

	var coreHosts adapters.CoreHosts
	var tokens adapters.HostTokens
	var address string
	if r.kind == adapters.AdapterFake {
		waarde := os.Getenv(fakeCoreHostsEnv)
		if waarde == "" {
			waarde = "ok"
		}
		reg, err := adapters.NewFakeRegistry(waarde, filepath.Join(r.st.dir, "fake-core-hosts.json"))
		if err != nil {
			return nil, err
		}
		coreHosts, tokens = reg, reg
		address = fakeHostAddress
		if ip, err := netip.ParseAddr(r.cfg.Host); err == nil && ip.Is4() {
			address = ip.String()
		}
	} else {
		coreHosts = adapters.NewRealCoreHosts(coreURL(r.cfg), user, password)
		run := pveumLocalRun
		if r.ro.SSH != nil {
			run = pveumSSHRun(*r.ro.SSH)
		}
		tokens = &adapters.RealHostTokens{Run: run}
		address = r.ro.Address
	}
	r.out.msg["hostAddress"] = address

	spec := installer.RegisterSpec{Name: r.spec.Hostname, Address: address, Port: adapters.CoreHostPort}
	onSkip := func() {
		r.out.msg["stepDone.register-host"] = text("overgeslagen", "skipped")
	}
	step := installer.NewRegisterHostStep(coreHosts, tokens, spec, time.Sleep, onSkip)
	return []installer.Step{withLocalRegister(step, r.localHostSync(spec))}, nil
}

// pveumLocalRun voert argv uit op deze host via os/exec (zonder shell). Een niet-nul
// exitcode is geen fout van deze functie maar staat in ExecResult.ExitCode.
func pveumLocalRun(ctx context.Context, argv []string) (adapters.ExecResult, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	res := adapters.ExecResult{Stdout: stdout.String(), Stderr: stderr.String()}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		res.ExitCode = exitErr.ExitCode()
		return res, nil
	}
	return res, err
}

// pveumSSHRun geeft een uitvoerder die argv via SSH op de host draait; elk argument
// wordt enkelvoudig aangehaald en de verbinding wordt per aanroep gesloten.
func pveumSSHRun(target adapters.SSHTarget) func(ctx context.Context, argv []string) (adapters.ExecResult, error) {
	return func(ctx context.Context, argv []string) (adapters.ExecResult, error) {
		client := adapters.NewRealSSH()
		defer client.Close()
		if err := client.Connect(ctx, target); err != nil {
			return adapters.ExecResult{}, err
		}
		quoted := make([]string, len(argv))
		for i, a := range argv {
			quoted[i] = "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
		}
		return client.Run(ctx, strings.Join(quoted, " "))
	}
}

// rollbackWanted: moet een mislukte run teruggedraaid worden? Waar als
// sc.RollbackOnFailure of failedStep == installer.StepCore of auto; maar NOOIT als
// failedStep == installer.StepRegisterHost (Core blijft draaien, geen terugdraaien).
func rollbackWanted(sc adapters.Scenario, failedStep string, auto bool) bool {
	if failedStep == installer.StepRegisterHost {
		return false
	}
	return sc.RollbackOnFailure || failedStep == installer.StepCore || auto
}
