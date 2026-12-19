package cli

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"os/exec"
	"strings"

	"fosyxinstaller/features/adapters"
)

// Vaste waarden van het tijdelijke token op de Proxmox-host zelf.
const (
	autoTokenUser     = "root@pam"
	autoTokenPrefix   = "fosyx-installer-"
	autoTokenAddress  = "127.0.0.1"
	autoTokenPort     = "8006"
	autoTokenCertFile = "/etc/pve/local/pve-ssl.pem"
)

// localHost is alles wat het automatische token van de host nodig heeft; tests vervangen localHostEnv.
type localHost struct {
	IsRoot   func() bool
	LookPath func(name string) (string, error)
	Run      func(ctx context.Context, argv []string) (adapters.ExecResult, error)
	Hostname func() (string, error)
	ReadFile func(path string) ([]byte, error)
	Dial     func(ctx context.Context, addr string) ([]byte, error) // DER van het servercertificaat
	Rand     io.Reader
}

// localToken is een tijdelijk token; Secret komt nooit in uitvoer of argv buiten pveum add/remove.
type localToken struct {
	Name        string // fosyx-installer-<random>
	ID          string // root@pam!<Name>
	Secret      string
	Node        string
	Fingerprint string // SHA-256, AB:CD:...
}

// localHostEnv is de echte omgeving; tests zetten hem terug met t.Cleanup.
var localHostEnv = realLocalHost()

// runInstallFn is runInstall; vervangbaar in tests.
var runInstallFn = runInstall

func realLocalHost() localHost {
	return localHost{
		IsRoot:   func() bool { return os.Geteuid() == 0 },
		LookPath: exec.LookPath,
		Run:      pveumLocalRun,
		Hostname: os.Hostname,
		ReadFile: os.ReadFile,
		Dial:     dialLocalCert,
		Rand:     randReader(),
	}
}

// dialLocalCert haalt het certificaat van pveproxy op (zelfondertekend: alleen om de vingerafdruk te lezen).
func dialLocalCert(ctx context.Context, addr string) ([]byte, error) {
	d := tls.Dialer{Config: &tls.Config{InsecureSkipVerify: true}} // #nosec G402 -- alleen het eigen certificaat lezen
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	certs := conn.(*tls.Conn).ConnectionState().PeerCertificates
	if len(certs) == 0 {
		return nil, errors.New("geen certificaat ontvangen van " + addr)
	}
	return certs[0].Raw, nil
}

// fingerprintOfDER geeft de SHA-256-vingerafdruk als AB:CD:... (hoofdletters).
func fingerprintOfDER(der []byte) string {
	sum := sha256.Sum256(der)
	h := strings.ToUpper(hex.EncodeToString(sum[:]))
	parts := make([]string, 0, 32)
	for i := 0; i < len(h); i += 2 {
		parts = append(parts, h[i:i+2])
	}
	return strings.Join(parts, ":")
}

// autoTokenName maakt de tokennaam uit willekeurige bytes.
func autoTokenName(random []byte) string {
	return autoTokenPrefix + hex.EncodeToString(random)
}

func autoTokenAddArgv(name string) []string {
	return []string{"pveum", "user", "token", "add", autoTokenUser, name, "--privsep", "0", "--output-format", "json"}
}

func autoTokenRemoveArgv(name string) []string {
	return []string{"pveum", "user", "token", "remove", autoTokenUser, name}
}

// autoTokenFlags zijn de vlaggen die de install met het tijdelijke token gebruikt. Ze komen VOOR
// de gebruikersvlaggen, zodat een expliciete waarde (bv. --node) wint.
func autoTokenFlags(t localToken) []string {
	return []string{
		"--address", autoTokenAddress, "--port", autoTokenPort,
		"--token-id", t.ID, "--node", t.Node, "--cert-fingerprint", t.Fingerprint,
	}
}

// autoTokenFor maakt zo nodig het tijdelijke token. Geeft de vlaggen, het geheim, de opruimfunctie
// (altijd aanroepbaar) en een exitcode (exitOK of exitFailure). Niet eligible: alles ongewijzigd.
func autoTokenFor(args []string, opts adapters.GlobalOptions, secret string, out output) ([]string, string, func(), int) {
	noop := func() {}
	env := localHostEnv
	name := firstNonEmpty(opts.Adapter, os.Getenv(adapters.EnvAdapter))
	if name == "" && firstNonEmpty(opts.Scenario, os.Getenv(adapters.EnvScenario)) != "" {
		name = adapters.AdapterFake
	}
	_, pveumErr := env.LookPath("pveum")
	if !autoTokenEligible(args, secret, name, env.IsRoot(), pveumErr == nil) {
		return args, secret, noop, exitOK
	}
	tok, err := createLocalToken(context.Background(), env, out.redact.Add)
	if err != nil {
		return args, secret, noop, out.failure(exitFailure, out.redact.Redact(err.Error()))
	}
	out.redact.Add(tok.Secret)
	release := func() { removeLocalToken(context.Background(), env, tok.Name) }
	return append(autoTokenFlags(tok), args...), tok.Secret, release, exitOK
}

var _ = bytes.NewReader
