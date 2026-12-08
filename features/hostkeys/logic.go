package hostkeys

import (
	"errors"
	"strings"
	"unicode"
)

// ErrBadFingerprint: de vingerafdruk is leeg of begint niet met "SHA256:".
var ErrBadFingerprint = errors.New("invalid fingerprint")

// NormalizeFingerprint maakt van invoer een vergelijkbare vingerafdruk.
// Spaties rondom worden verwijderd; het voorvoegsel "SHA256:" mag in elke
// hoofdletter-variant staan en wordt "SHA256:" (de rest blijft hoofdlettergevoelig,
// want base64). Afsluitende "=" na de rest worden verwijderd (OpenSSH toont
// SHA256 zonder padding). Fout (ErrBadFingerprint): leeg, ander voorvoegsel, lege
// rest of witruimte/controletekens binnen de rest. Voorbeeld: " sha256:AbC= " -> "SHA256:AbC".
func NormalizeFingerprint(s string) (string, error) {
	t := strings.TrimSpace(s)
	if len(t) < len(fingerprintPrefix) || !strings.EqualFold(t[:len(fingerprintPrefix)], fingerprintPrefix) {
		return "", ErrBadFingerprint
	}
	rest := strings.TrimRight(t[len(fingerprintPrefix):], "=")
	if rest == "" {
		return "", ErrBadFingerprint
	}
	for _, r := range rest {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return "", ErrBadFingerprint
		}
	}
	return fingerprintPrefix + rest, nil
}

// Decide vergelijkt de getoonde vingerafdruk (shown) met de bewaarde (stored, alleen
// geldig als hasStored). Beide zijn al genormaliseerd.
// Geen bewaarde sleutel: DecisionAsk. Gelijk: DecisionKnown. Anders: DecisionChanged.
func Decide(stored string, hasStored bool, shown string) Decision {
	if !hasStored {
		return DecisionAsk
	}
	if stored == shown {
		return DecisionKnown
	}
	return DecisionChanged
}

// ParseAnswer geeft true als de regel een ja is: na trimmen en zonder hoofdletters
// "j", "ja", "y" of "yes". Alles anders (ook leeg of "nee") is false.
func ParseAnswer(line string) bool {
	switch strings.ToLower(strings.TrimSpace(line)) {
	case "j", "ja", "y", "yes":
		return true
	}
	return false
}
