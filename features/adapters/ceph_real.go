package adapters

import (
	"context"
	"fmt"
	"strings"
)

// RealCeph richt Ceph in op een Proxmox-host via SSH (pveceph, radosgw).
// Eén node = testmodus met één OSD op een virtuele schijf (lusbestand);
// bij een bestaand cluster (pveceph draait al) wordt dat gebruikt.
// Daarna RGW, een S3-gebruiker en een bucket. Fouten bevatten nooit de sleutels.
type RealCeph struct {
	SSH  SSHClient
	Host string // IPv4-adres van de host waar RGW luistert
	Port int    // RGW-poort; 0 = 7480
}

func (c *RealCeph) endpoint() string {
	p := c.Port
	if p == 0 {
		p = 7480
	}
	return fmt.Sprintf("%s:%d", c.Host, p)
}

// run voert een commando uit; fouten worden zonder geheimen gemeld.
func (c *RealCeph) run(ctx context.Context, step, cmd string, secrets []string) (ExecResult, error) {
	if c.SSH == nil || c.Host == "" {
		return ExecResult{}, fmt.Errorf("Ceph: geen bereikbare host ingesteld (stap %q)", step)
	}
	res, err := c.SSH.Run(ctx, cmd)
	if err != nil {
		return res, fmt.Errorf("Ceph-stap %q mislukt: host niet bereikbaar: %s", step, maskSecrets(err.Error(), secrets))
	}
	if res.ExitCode != 0 {
		msg := strings.TrimSpace(maskSecrets(res.Stderr, secrets))
		return res, fmt.Errorf("Ceph-stap %q mislukt (exitcode %d): %s", step, res.ExitCode, msg)
	}
	return res, nil
}

func (c *RealCeph) Exists(ctx context.Context, name string) (bool, error) {
	res, err := c.SSH2(ctx)
	_ = res
	if err != nil {
		return false, err
	}
	r, err := c.run(ctx, "gebruiker controleren", "radosgw-admin user info --uid="+shellQuote(name)+" >/dev/null 2>&1; echo $?", nil)
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(r.Stdout) == "0", nil
}

// SSH2 controleert dat de verbinding bestaat (zonder iets uit te voeren).
func (c *RealCeph) SSH2(ctx context.Context) (struct{}, error) {
	if c.SSH == nil || c.Host == "" {
		return struct{}{}, fmt.Errorf("Ceph: geen bereikbare host ingesteld")
	}
	return struct{}{}, nil
}

// Create: cluster controleren/opbouwen, RGW, gebruiker en bucket.
func (c *RealCeph) Create(ctx context.Context, name string) error {
	a := DeriveS3Access(name)
	sec := a.Secrets()
	steps := []struct{ name, cmd string }{
		{"Ceph-cluster controleren of opbouwen", "ceph -s >/dev/null 2>&1 || (pveceph init && pveceph mon create && pveceph mgr create && " +
			"truncate -s 20G /var/lib/fosyx-osd.img && pveceph osd create \"$(losetup -f --show /var/lib/fosyx-osd.img)\")"},
		{"RGW installeren", "command -v radosgw >/dev/null 2>&1 || apt-get install -y radosgw"},
		{"S3-gebruiker aanmaken", "radosgw-admin user info --uid=" + shellQuote(name) + " >/dev/null 2>&1 || radosgw-admin user create --uid=" +
			shellQuote(name) + " --display-name=" + shellQuote(name) + " --access-key=" + shellQuote(a.AccessKey) + " --secret=" + shellQuote(a.SecretKey)},
		{"bucket aanmaken", "s3cmd --host=" + shellQuote(c.endpoint()) + " --host-bucket= --no-ssl --access_key=" + shellQuote(a.AccessKey) +
			" --secret_key=" + shellQuote(a.SecretKey) + " mb s3://" + shellQuote(a.Bucket) + " || true"},
	}
	for _, s := range steps {
		if _, err := c.run(ctx, s.name, s.cmd, sec); err != nil {
			return err
		}
	}
	return nil
}

// Access geeft endpoint, bucket en sleutels; de gebruiker moet bestaan.
func (c *RealCeph) Access(ctx context.Context, name string) (S3Access, error) {
	ok, err := c.Exists(ctx, name)
	if err != nil {
		return S3Access{}, err
	}
	if !ok {
		return S3Access{}, fmt.Errorf("Ceph-instantie %q bestaat niet", name)
	}
	a := DeriveS3Access(name)
	a.Endpoint = c.endpoint()
	return a, nil
}

func (c *RealCeph) Delete(ctx context.Context, name string) error {
	_, err := c.run(ctx, "gebruiker verwijderen", "radosgw-admin user rm --uid="+shellQuote(name)+" --purge-data || true", nil)
	return err
}
