package license

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"testing"
	"time"
)

func keys(t *testing.T) (ed25519.PublicKey, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return pub, priv
}

func TestVerify(t *testing.T) {
	pub, priv := keys(t)
	_, other := keys(t)
	lic := License{Customer: "Acme", Expires: "2030-06-15", MaxNodes: 3}
	good := Sign(priv, lic)
	day := func(s string) time.Time { v, _ := time.Parse(time.RFC3339, s); return v }
	tests := []struct {
		name string
		key  string
		now  time.Time
		want error
	}{
		{"geldig", good, day("2029-01-01T00:00:00Z"), nil},
		{"vervaldag laat op de dag", good, day("2030-06-15T23:59:59Z"), nil},
		{"vervaldag in andere zone telt UTC", good, day("2030-06-16T01:00:00+02:00"), nil},
		{"dag erna verlopen", good, day("2030-06-16T00:00:00Z"), ErrExpired},
		{"vervalst met andere sleutel", Sign(other, lic), day("2029-01-01T00:00:00Z"), ErrSignature},
		{"geen punt", "abc", day("2029-01-01T00:00:00Z"), ErrFormat},
		{"geen base64", "!!!.???", day("2029-01-01T00:00:00Z"), ErrFormat},
		{"spaties rondom", "  " + good + "\n", day("2029-01-01T00:00:00Z"), nil},
		{"geen klant", Sign(priv, License{Expires: "2030-06-15", MaxNodes: 2}), day("2029-01-01T00:00:00Z"), ErrInvalid},
		{"slechte datum", Sign(priv, License{Customer: "A", Expires: "morgen", MaxNodes: 2}), day("2029-01-01T00:00:00Z"), ErrInvalid},
		{"nul nodes", Sign(priv, License{Customer: "A", Expires: "2030-06-15"}), day("2029-01-01T00:00:00Z"), ErrInvalid},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Verify(tc.key, pub, tc.now)
			if !errors.Is(err, tc.want) || (tc.want == nil && got != lic) {
				t.Errorf("Verify = %+v, %v; wil %v", got, err, tc.want)
			}
		})
	}
}

func TestParsePublicKey(t *testing.T) {
	pub, _ := keys(t)
	if got, err := ParsePublicKey(" " + hex.EncodeToString(pub) + " "); err != nil || !got.Equal(pub) {
		t.Errorf("geldig: %v", err)
	}
	for _, bad := range []string{"", "zz", "abcd"} {
		if _, err := ParsePublicKey(bad); !errors.Is(err, ErrNoPublicKey) {
			t.Errorf("%q: %v", bad, err)
		}
	}
}

func TestHostLimit(t *testing.T) {
	if HostLimit(License{MaxNodes: 5}, true) != 5 || HostLimit(License{MaxNodes: 5}, false) != 1 || HostLimit(License{MaxNodes: 1}, true) != 1 {
		t.Error("limiet klopt niet")
	}
}
