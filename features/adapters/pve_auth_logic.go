package adapters

import (
	"encoding/json"
	"errors"
	"io"
	"sort"
	"strings"
)

// ParseTFAChallenge haalt de tweede-factortypen uit het ticket dat Proxmox teruggeeft als er een
// tweede factor nodig is. Zo'n ticket begint met "PVE:!tfa!" gevolgd door JSON, bv.
// `PVE:!tfa!{"totp":true,"recovery":"available","webauthn":{"challenge":"x"}}` (eventueel met een
// staart zoals "::handtekening"). Decodeer vanaf de eerste '{' met json.Decoder (staart negeren).
// Een type telt mee als de waarde niet false, null, 0, "" of "0" is; het type "challenge" is geen type.
// Geef de sleutels gesorteerd terug. Geen "!tfa!" of ongeldige JSON: een fout. Zoek zo nodig het formaat op
// in de Proxmox-documentatie. Het ticket komt nooit in de foutmelding.
func ParseTFAChallenge(ticket string) ([]string, error) {
	const marker = "!tfa!"
	idx := strings.Index(ticket, marker)
	if idx < 0 {
		return nil, errors.New("geen tweede-factor challenge in ticket")
	}
	rest := ticket[idx+len(marker):]
	brace := strings.IndexByte(rest, '{')
	if brace < 0 {
		return nil, errors.New("tweede-factor challenge heeft geen JSON")
	}
	dec := json.NewDecoder(strings.NewReader(rest[brace:]))
	var fields map[string]json.RawMessage
	if err := dec.Decode(&fields); err != nil {
		return nil, errors.New("ongeldige JSON in tweede-factor challenge")
	}
	out := make([]string, 0, len(fields))
	for key, raw := range fields {
		if key == "challenge" {
			continue
		}
		switch strings.TrimSpace(string(raw)) {
		case "false", "null", "0", `""`, `"0"`:
			continue
		}
		out = append(out, key)
	}
	sort.Strings(out)
	return out, nil
}

// TFASupported is waar als types "totp" bevat (ook als er daarnaast recovery, webauthn of yubico is).
func TFASupported(types []string) bool {
	for _, t := range types {
		if t == "totp" {
			return true
		}
	}
	return false
}

// tokenNameAlphabet is het alfabet van de 6 willekeurige tekens in een tokennaam.
const tokenNameAlphabet = "abcdefghijklmnopqrstuvwxyz0123456789"

// NewTokenName geeft "fosyx-installer-" + 6 tekens uit tokenNameAlphabet, gelezen uit r (bv. crypto/rand.Reader;
// zonder modulo-bias: verwerp bytes >= 252). Te weinig bytes (EOF): fout. Zo is de uitkomst in tests vast.
func NewTokenName(r io.Reader) (string, error) {
	const want = 6
	out := make([]byte, 0, want)
	var one [1]byte
	for len(out) < want {
		if _, err := io.ReadFull(r, one[:]); err != nil {
			return "", err
		}
		if one[0] >= 252 {
			continue
		}
		out = append(out, tokenNameAlphabet[int(one[0])%len(tokenNameAlphabet)])
	}
	return "fosyx-installer-" + string(out), nil
}

// TokenIDFor geeft het volledige token-id "<user>!<name>".
func TokenIDFor(user, name string) string { return user + "!" + name }
