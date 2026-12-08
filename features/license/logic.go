package license

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Sign maakt een sleutel "base64url(payload).base64url(handtekening)" (RawURLEncoding); de handtekening
// is ed25519 over de payload-bytes (json.Marshal(l)). Bedoeld voor tests en het uitgeven van sleutels.
func Sign(priv ed25519.PrivateKey, l License) string {
	payload, _ := json.Marshal(l)
	sig := ed25519.Sign(priv, payload)
	return base64.RawURLEncoding.EncodeToString(payload) + "." + base64.RawURLEncoding.EncodeToString(sig)
}

// HostLimit geeft het aantal toegestane hosts: l.MaxNodes als valid en MaxNodes > 1, anders 1.
func HostLimit(l License, valid bool) int {
	if valid && l.MaxNodes > 1 {
		return l.MaxNodes
	}
	return 1
}

// ParsePublicKey leest een ed25519-publieke sleutel uit hex (spaties rondom weggehaald).
// Leeg: ErrNoPublicKey. Geen geldige hex of niet ed25519.PublicKeySize (32) bytes: een fout
// die ErrNoPublicKey wikkelt (fmt.Errorf("%w: ...", ErrNoPublicKey)).
func ParsePublicKey(s string) (ed25519.PublicKey, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, ErrNoPublicKey
	}
	b, err := hex.DecodeString(s)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrNoPublicKey, err)
	}
	if len(b) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("%w: verwacht %d bytes, kreeg %d", ErrNoPublicKey, ed25519.PublicKeySize, len(b))
	}
	return ed25519.PublicKey(b), nil
}

// Verify controleert een sleutel offline. Stappen, in deze volgorde:
//  1. strings.TrimSpace; precies twee delen gescheiden door "." (anders ErrFormat);
//  2. beide delen base64.RawURLEncoding-decoderen (fout: ErrFormat);
//  3. ed25519.Verify(pub, payloadBytes, sig) (onwaar: ErrSignature; ook als len(pub) != 32);
//  4. payload JSON naar License (fout: ErrInvalid); Customer niet leeg, MaxNodes >= 1 en Expires als
//     time.Parse("2006-01-02") (anders ErrInvalid);
//  5. verlopen als de UTC-datum van now NA Expires ligt: de vervaldag zelf is nog geldig (ErrExpired).
//
// Geef bij succes de License terug. Fouten zijn exact de sentinel-waarden (errors.Is werkt).
func Verify(key string, pub ed25519.PublicKey, now time.Time) (License, error) {
	parts := strings.Split(strings.TrimSpace(key), ".")
	if len(parts) != 2 {
		return License{}, ErrFormat
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return License{}, ErrFormat
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return License{}, ErrFormat
	}
	if len(pub) != ed25519.PublicKeySize || !ed25519.Verify(pub, payload, sig) {
		return License{}, ErrSignature
	}
	var l License
	if err := json.Unmarshal(payload, &l); err != nil {
		return License{}, ErrInvalid
	}
	if l.Customer == "" || l.MaxNodes < 1 {
		return License{}, ErrInvalid
	}
	exp, err := time.Parse("2006-01-02", l.Expires)
	if err != nil {
		return License{}, ErrInvalid
	}
	y, m, d := now.UTC().Date()
	today := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	if today.After(exp) {
		return License{}, ErrExpired
	}
	return l, nil
}
