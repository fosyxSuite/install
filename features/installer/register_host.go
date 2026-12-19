package installer

import (
	"context"
	"errors"
	"fmt"
	"time"

	"fosyxinstaller/features/adapters"
)

// StepRegisterHost is de laatste stap: de Proxmox-host registreren in Core.
const StepRegisterHost = "register-host"

// Wachttijd tot Core de host als 'verbonden' toont.
const (
	RegisterInterval = 2 * time.Second
	RegisterAttempts = 15
)

// ErrCELimit: de Community Edition kent één host en er staat al een andere in Core.
var ErrCELimit = errors.New("de Community Edition ondersteunt één host en Core heeft al een host met een ander adres")

// RegisterSpec beschrijft de te registreren host (poort is altijd adapters.CoreHostPort).
type RegisterSpec struct {
	Name    string
	Address string // IPv4
	Port    int
}

// RegisterDecision is wat er moet gebeuren.
type RegisterDecision string

const (
	RegisterSkip         RegisterDecision = "skip"          // host staat al in Core
	RegisterNew          RegisterDecision = "new"           // token + host aanmaken
	RegisterReplaceToken RegisterDecision = "replace-token" // eerst token verwijderen, dan nieuw
)

// DecideRegistration beslist op basis van de hosts in Core. Regels, in volgorde:
//  1. een host met hetzelfde Address → RegisterSkip (ook als het token ontbreekt);
//  2. anders len(hosts) >= 1 → "", ErrCELimit;
//  3. anders tokenExists → RegisterReplaceToken;
//  4. anders RegisterNew.
func DecideRegistration(hosts []adapters.CoreHost, address string, tokenExists bool) (RegisterDecision, error) {
	for _, h := range hosts {
		if h.Address == address {
			return RegisterSkip, nil
		}
	}
	if len(hosts) >= 1 {
		return "", ErrCELimit
	}
	if tokenExists {
		return RegisterReplaceToken, nil
	}
	return RegisterNew, nil
}

// HostConnected is waar als er een host met dit adres is met Status "verbonden".
func HostConnected(hosts []adapters.CoreHost, address string) bool {
	for _, h := range hosts {
		if h.Address == address && h.Status == adapters.HostStatusConnected {
			return true
		}
	}
	return false
}

// RegisterFailureText maakt de melding van een mislukte registratie:
// "host registreren mislukt: <cause>". Is cause niet ErrCELimit, voeg dan toe:
// " Core blijft draaien. Voeg de host handmatig toe in Core: Hosts → Host toevoegen
// (naam <Name>, adres <Address>, poort 8006)." Bij ErrCELimit komt er in plaats daarvan:
// " Core blijft draaien. De limiet van één host geldt voor de Community Edition." Nooit een token.
func RegisterFailureText(cause error, spec RegisterSpec) string {
	base := fmt.Sprintf("host registreren mislukt: %v.", cause)
	if errors.Is(cause, ErrCELimit) {
		return base + " Core blijft draaien. De limiet van één host geldt voor de Community Edition."
	}
	return base + fmt.Sprintf(" Core blijft draaien. Voeg de host handmatig toe in Core: Hosts → Host toevoegen (naam %s, adres %s, poort 8006).", spec.Name, spec.Address)
}

// registerError draagt de leesbare tekst en behoudt de oorzaak voor errors.Is.
type registerError struct {
	text  string
	cause error
}

func (e *registerError) Error() string { return e.text }
func (e *registerError) Unwrap() error { return e.cause }

// registerStepError verpakt cause als "stap register-host mislukt: <tekst>".
func registerStepError(cause error, spec RegisterSpec) error {
	inner := &registerError{text: RegisterFailureText(cause, spec), cause: cause}
	return fmt.Errorf("stap %s mislukt: %w", StepRegisterHost, inner)
}

// waitConnected controleert via ListHosts tot de host verbonden is (max RegisterAttempts).
func waitConnected(ctx context.Context, hosts adapters.CoreHosts, address string, sleep func(time.Duration)) error {
	for i := 0; i < RegisterAttempts; i++ {
		list, err := hosts.ListHosts(ctx)
		if err != nil {
			return err
		}
		if HostConnected(list, address) {
			return nil
		}
		if i < RegisterAttempts-1 {
			sleep(RegisterInterval)
		}
	}
	return errors.New("host staat in Core maar is niet verbonden")
}

// runRegisterHost voert de stap uit: lijst hosts en token op, beslist, maakt zo nodig
// token + host aan en wacht tot de host verbonden is. Altijd Created{}.
func runRegisterHost(ctx context.Context, hosts adapters.CoreHosts, tokens adapters.HostTokens, spec RegisterSpec, sleep func(time.Duration), onSkip func()) (Created, error) {
	fail := func(err error) (Created, error) { return Created{}, registerStepError(err, spec) }
	list, err := hosts.ListHosts(ctx)
	if err != nil {
		return fail(err)
	}
	exists, err := tokens.TokenExists(ctx)
	if err != nil {
		return fail(err)
	}
	decision, err := DecideRegistration(list, spec.Address, exists)
	if err != nil {
		return fail(err)
	}
	if decision == RegisterSkip {
		if err := waitConnected(ctx, hosts, spec.Address, sleep); err != nil {
			return fail(err)
		}
		if onSkip != nil {
			onSkip()
		}
		return Created{}, nil
	}
	if decision == RegisterReplaceToken {
		if err := tokens.DeleteToken(ctx); err != nil {
			return fail(err)
		}
	}
	id, secret, err := tokens.CreateToken(ctx)
	if err != nil {
		return fail(err)
	}
	port := spec.Port
	if port == 0 {
		port = adapters.CoreHostPort
	}
	in := adapters.CoreHostInput{Name: spec.Name, Address: spec.Address, Port: port, TokenID: id, TokenSecret: secret}
	if err := hosts.AddHost(ctx, in); err != nil {
		return fail(err)
	}
	if err := waitConnected(ctx, hosts, spec.Address, sleep); err != nil {
		return fail(err)
	}
	return Created{}, nil
}

// NewRegisterHostStep bouwt de stap. Geen Undo (Core blijft draaien). Check: host verbonden.
func NewRegisterHostStep(hosts adapters.CoreHosts, tokens adapters.HostTokens, spec RegisterSpec, sleep func(time.Duration), onSkip func()) Step {
	return Step{
		Name: StepRegisterHost,
		Run: func(ctx context.Context) (Created, error) {
			return runRegisterHost(ctx, hosts, tokens, spec, sleep, onSkip)
		},
		Check: func(ctx context.Context) (bool, error) {
			list, err := hosts.ListHosts(ctx)
			return err == nil && HostConnected(list, spec.Address), nil
		},
	}
}

// HostRegistered is voor het JSON-veld host_registered. present = res bevat de stap
// register-host. registered = die stap heeft status done of already_done.
func HostRegistered(res RunResult) (registered, present bool) {
	for _, s := range res.Steps {
		if s.Name == StepRegisterHost {
			return s.Status == StatusDone || s.Status == StatusAlreadyDone, true
		}
	}
	return false, false
}
