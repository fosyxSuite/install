package adapters

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"strings"

	"golang.org/x/crypto/ssh"
)

// StdinRunner is een SSH-client die een opdracht met stdin kan uitvoeren (nodig voor `sudo -S`).
type StdinRunner interface {
	RunStdin(ctx context.Context, cmd, stdin string) (ExecResult, error)
}

// ConnectPassword verbindt met addr (zonder poort: 22) als user met een wachtwoord
// (ssh.Password). Net als Connect: is fingerprint leeg, dan weigert hij ("geen bevestigde vingerafdruk ...");
// de HostKeyCallback accepteert alleen een sleutel met ssh.FingerprintSHA256(key) == fingerprint.
// Gebruik handshake(ctx, addr, cfg) en zet s.client zoals in Connect (eerst s.Close()). Foutmelding:
// "SSH-verbinding met <addr> mislukt: <oorzaak van ssh>"; het wachtwoord komt NOOIT in een fout.
func (s *RealSSH) ConnectPassword(ctx context.Context, addr, user, password, fingerprint string) error {
	if fingerprint == "" {
		return fmt.Errorf("geen bevestigde vingerafdruk van de hostsleutel; bevestig die eerst")
	}
	cfg := &ssh.ClientConfig{
		User: user,
		Auth: []ssh.AuthMethod{ssh.Password(password)},
		HostKeyCallback: func(_ string, _ net.Addr, key ssh.PublicKey) error {
			if ssh.FingerprintSHA256(key) != fingerprint {
				return fmt.Errorf("hostsleutel komt niet overeen met de bevestigde vingerafdruk")
			}
			return nil
		},
		Timeout: sshTimeout,
	}
	client, err := handshake(ctx, addr, cfg)
	if err != nil {
		return fmt.Errorf("SSH-verbinding met %s mislukt: %v", addr, err)
	}
	s.Close()
	s.client = client
	return nil
}

// RunStdin is Run (zie real_ssh.go: zelfde sessie, stdout/stderr, ExitError -> ExitCode, ctx-annulering)
// maar met sess.Stdin = strings.NewReader(stdin). Niet verbonden: fout "niet verbonden".
func (s *RealSSH) RunStdin(ctx context.Context, cmd, stdin string) (ExecResult, error) {
	if s.client == nil {
		return ExecResult{}, fmt.Errorf("niet verbonden")
	}
	sess, err := s.client.NewSession()
	if err != nil {
		return ExecResult{}, fmt.Errorf("SSH-sessie openen mislukt: %v", err)
	}
	defer sess.Close()
	var stdout, stderr bytes.Buffer
	sess.Stdin = strings.NewReader(stdin)
	sess.Stdout = &stdout
	sess.Stderr = &stderr
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-ctx.Done():
			sess.Close()
		case <-done:
		}
	}()
	err = sess.Run(cmd)
	res := ExecResult{Stdout: stdout.String(), Stderr: stderr.String()}
	var exitErr *ssh.ExitError
	if errors.As(err, &exitErr) {
		res.ExitCode = exitErr.ExitStatus()
		return res, nil
	}
	if err != nil {
		if ctx.Err() != nil {
			return res, ctx.Err()
		}
		return res, fmt.Errorf("commando uitvoeren mislukt: %v", err)
	}
	return res, nil
}

// NewSetWithSSH is NewSetSSH met een kant-en-klare SSH-client (bv. remote.SudoSSH). Is ssh nil of kind
// de nepadapter, dan is het exact NewSet. Anders valideert NewSet eerst (zelfde fout) en geeft hij
// Set{Kind, Proxmox: NewRealProxmox(baseURL(rc.Address), node, rc.TokenID, rc.Secret, rc.CertFingerprint, ssh), SSH: ssh}
// met node standaard "pve".
func NewSetWithSSH(kind string, sc Scenario, rc RealConfig, ssh SSHClient) (Set, error) {
	set, err := NewSet(kind, sc, rc)
	if err != nil || ssh == nil || kind == AdapterFake {
		return set, err
	}
	node := rc.Node
	if node == "" {
		node = "pve"
	}
	pm := NewRealProxmox(baseURL(rc.Address), node, rc.TokenID, rc.Secret, rc.CertFingerprint, ssh)
	return Set{Kind: kind, Proxmox: pm, SSH: ssh}, nil
}

var _ StdinRunner = (*RealSSH)(nil)
