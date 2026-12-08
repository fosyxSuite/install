package adapters

import (
	"context"
	"fmt"
	"strings"
	"sync"
)

// lazySSH is een SSHClient die bij het eerste Run verbindt met target (de installer
// bevestigt de hostsleutel vooraf en geeft de vingerafdruk mee). Zo hoeft niemand Connect aan
// te roepen vóór ExecInLXC of CheckSSH.
type lazySSH struct {
	inner  *RealSSH
	target SSHTarget
	mu     sync.Mutex
	done   bool
}

// ensureConnected verbindt één keer via s.inner.Connect(ctx, s.target) (onder s.mu); bij succes
// done=true. Een fout wordt "SSH-verbinding met de host mislukt: <oorzaak>"; de privésleutel
// (s.target.PrivateKeyPEM) komt er nooit in. Na een fout wordt bij de volgende aanroep opnieuw geprobeerd.
func (s *lazySSH) ensureConnected(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.done {
		return nil
	}
	if err := s.inner.Connect(ctx, s.target); err != nil {
		return fmt.Errorf("SSH-verbinding met de host mislukt: %s", redactTarget(err.Error(), s.target))
	}
	s.done = true
	return nil
}

func (s *lazySSH) Connect(ctx context.Context, t SSHTarget) error {
	return s.inner.Connect(ctx, t)
}

func (s *lazySSH) HostKeyFingerprint(ctx context.Context, addr string) (string, error) {
	return s.inner.HostKeyFingerprint(ctx, addr)
}

func (s *lazySSH) Run(ctx context.Context, cmd string) (ExecResult, error) {
	if err := s.ensureConnected(ctx); err != nil {
		return ExecResult{}, err
	}
	return s.inner.Run(ctx, cmd)
}

func (s *lazySSH) Close() error { return s.inner.Close() }

// NewSetSSH is NewSet, maar met een SSH-doel voor de echte adapter. Is target nil, of is kind
// de nepadapter, dan is het exact NewSet. Anders valideert NewSet eerst (zelfde fout), en
// bouwt NewSetSSH daarna RealProxmox met een lazySSH als SSH-client (Set.SSH is dezelfde client).
// Heeft target geen sleutel, dan wordt een tijdelijke sleutel in het geheugen gemaakt.
func NewSetSSH(kind string, sc Scenario, rc RealConfig, target *SSHTarget) (Set, error) {
	set, err := NewSet(kind, sc, rc)
	if err != nil || target == nil || kind == AdapterFake {
		return set, err
	}
	node := rc.Node
	if node == "" {
		node = "pve"
	}
	t := *target
	if len(t.PrivateKeyPEM) == 0 {
		if t.PrivateKeyPEM, err = ephemeralKeyPEM(); err != nil {
			return Set{}, fmt.Errorf("tijdelijke SSH-sleutel maken is mislukt")
		}
	}
	ssh := &lazySSH{inner: NewRealSSH(), target: t}
	pm := NewRealProxmox(baseURL(rc.Address), node, rc.TokenID, rc.Secret, rc.CertFingerprint, ssh)
	return Set{Kind: kind, Proxmox: pm, SSH: ssh}, nil
}

// redactTarget is een hulp voor foutteksten: vervangt de sleutel door ***.
func redactTarget(text string, t SSHTarget) string {
	if len(t.PrivateKeyPEM) == 0 {
		return text
	}
	return strings.ReplaceAll(text, string(t.PrivateKeyPEM), "***")
}
