package adapters

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
)

// RealSSH is de echte SSH-client (golang.org/x/crypto/ssh, BSD-3).
type RealSSH struct {
	client *ssh.Client
}

// NewRealSSH maakt een nog niet verbonden client.
func NewRealSSH() *RealSSH { return &RealSSH{} }

const sshTimeout = 15 * time.Second

// sshAddr voegt poort 22 toe als er geen poort in addr staat.
func sshAddr(addr string) string {
	if _, _, err := net.SplitHostPort(addr); err == nil {
		return addr
	}
	return net.JoinHostPort(strings.Trim(addr, "[]"), "22")
}

// handshake dialt addr en doet de SSH-handshake met cfg.
func handshake(ctx context.Context, addr string, cfg *ssh.ClientConfig) (*ssh.Client, error) {
	d := net.Dialer{Timeout: sshTimeout}
	conn, err := d.DialContext(ctx, "tcp", sshAddr(addr))
	if err != nil {
		return nil, err
	}
	_ = conn.SetDeadline(time.Now().Add(sshTimeout))
	c, chans, reqs, err := ssh.NewClientConn(conn, sshAddr(addr), cfg)
	if err != nil {
		conn.Close()
		return nil, err
	}
	_ = conn.SetDeadline(time.Time{})
	return ssh.NewClient(c, chans, reqs), nil
}

// Connect verbindt met t.Addr (zonder poort: 22) als t.User met de privésleutel
// t.PrivateKeyPEM (ssh.ParsePrivateKey). De HostKeyCallback accepteert alleen
// een sleutel waarvan ssh.FingerprintSHA256(key) gelijk is aan t.Fingerprint;
// is t.Fingerprint leeg, dan weigert Connect met een fout. Time-out 15 s of
// ctx. De sleutel zelf komt nooit in een foutmelding.
func (s *RealSSH) Connect(ctx context.Context, t SSHTarget) error {
	if t.Fingerprint == "" {
		return fmt.Errorf("geen bevestigde vingerafdruk van de hostsleutel; bevestig die eerst")
	}
	signer, err := ssh.ParsePrivateKey(t.PrivateKeyPEM)
	if err != nil {
		return fmt.Errorf("ongeldige SSH-sleutel")
	}
	cfg := &ssh.ClientConfig{
		User: t.User,
		Auth: []ssh.AuthMethod{ssh.PublicKeys(signer)},
		HostKeyCallback: func(_ string, _ net.Addr, key ssh.PublicKey) error {
			if ssh.FingerprintSHA256(key) != t.Fingerprint {
				return fmt.Errorf("hostsleutel komt niet overeen met de bevestigde vingerafdruk")
			}
			return nil
		},
		Timeout: sshTimeout,
	}
	client, err := handshake(ctx, t.Addr, cfg)
	if err != nil {
		return fmt.Errorf("SSH-verbinding met %s mislukt: %v", t.Addr, err)
	}
	s.Close()
	s.client = client
	return nil
}

// HostKeyFingerprint maakt een verbinding naar addr (zonder poort: 22), leest
// de hostsleutel via de HostKeyCallback, slaat hem op, breekt de handshake af
// en geeft ssh.FingerprintSHA256(key) terug. Er wordt niets vertrouwd of
// ingelogd.
func (s *RealSSH) HostKeyFingerprint(ctx context.Context, addr string) (string, error) {
	var found string
	errStop := errors.New("hostsleutel gelezen")
	cfg := &ssh.ClientConfig{
		User: "probe",
		HostKeyCallback: func(_ string, _ net.Addr, key ssh.PublicKey) error {
			found = ssh.FingerprintSHA256(key)
			return errStop
		},
		Timeout: sshTimeout,
	}
	client, err := handshake(ctx, addr, cfg)
	if client != nil {
		client.Close()
	}
	if found != "" {
		return found, nil
	}
	if err == nil {
		err = fmt.Errorf("geen hostsleutel ontvangen")
	}
	return "", fmt.Errorf("hostsleutel van %s ophalen mislukt: %v", addr, err)
}

// Run voert cmd uit in een nieuwe sessie op de verbonden client en geeft
// stdout, stderr en de exitcode (bij ssh.ExitError: die code en geen fout).
// Niet verbonden: fout.
func (s *RealSSH) Run(ctx context.Context, cmd string) (ExecResult, error) {
	if s.client == nil {
		return ExecResult{}, fmt.Errorf("niet verbonden")
	}
	sess, err := s.client.NewSession()
	if err != nil {
		return ExecResult{}, fmt.Errorf("SSH-sessie openen mislukt: %v", err)
	}
	defer sess.Close()
	var stdout, stderr bytes.Buffer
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

// Close sluit de verbinding (veilig als er geen is).
func (s *RealSSH) Close() error {
	if s.client == nil {
		return nil
	}
	err := s.client.Close()
	s.client = nil
	return err
}
