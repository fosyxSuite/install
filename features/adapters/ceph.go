package adapters

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
)

// Ceph is de adapter naar S3-objectopslag (Ceph RGW) onder een naam, bv. "<hostname>-ceph".
// Create is idempotent. Fouten bevatten nooit de sleutels.
type Ceph interface {
	Exists(ctx context.Context, name string) (bool, error)
	Create(ctx context.Context, name string) error
	Access(ctx context.Context, name string) (S3Access, error)
	Delete(ctx context.Context, name string) error
}

// S3Access zijn de S3-gegevens. De sleutels worden nooit getoond: niet met
// %v, %+v, %#v, %s, String() of GoString().
type S3Access struct {
	Endpoint  string // IPv4-adres (eventueel met poort)
	Bucket    string
	AccessKey string
	SecretKey string
}

const s3Redacted = "S3Access{endpoint=%s bucket=%s access_key=*** secret_key=***}"

func (a S3Access) String() string   { return fmt.Sprintf(s3Redacted, a.Endpoint, a.Bucket) }
func (a S3Access) GoString() string { return a.String() }

// Format dekt alle fmt-werkwoorden.
func (a S3Access) Format(f fmt.State, verb rune) { _, _ = f.Write([]byte(a.String())) }

// Secrets geeft de geheime waarden (voor maskeren).
func (a S3Access) Secrets() []string {
	var out []string
	for _, s := range []string{a.AccessKey, a.SecretKey} {
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

// DeriveS3Access leidt bucket en sleutels deterministisch van de naam af;
// de endpoint wordt door de aanroeper gezet.
func DeriveS3Access(name string) S3Access {
	ak := sha256.Sum256([]byte("fosyx-ceph-access:" + name))
	sk := sha256.Sum256([]byte("fosyx-ceph-secret:" + name))
	return S3Access{
		Bucket:    strings.ToLower(name),
		AccessKey: strings.ToUpper(hex.EncodeToString(ak[:]))[:20],
		SecretKey: base64.RawURLEncoding.EncodeToString(sk[:])[:40],
	}
}

// fakeCephIPv4 leidt een stabiel IPv4-adres van de naam af.
func fakeCephIPv4(name string) string {
	h := sha256.Sum256([]byte("fosyx-ceph-ip:" + name))
	return fmt.Sprintf("10.77.%d.%d", h[0], int(h[1])%249+2)
}

// maskSecrets vervangt alle geheimen in text door ***.
func maskSecrets(text string, secrets []string) string {
	for _, s := range secrets {
		if s != "" {
			text = strings.ReplaceAll(text, s, "***")
		}
	}
	return text
}
