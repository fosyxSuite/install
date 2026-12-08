package license

import "errors"

// License is de inhoud (payload) van een licentiesleutel.
type License struct {
	Customer string `json:"customer"`
	Expires  string `json:"expires"` // JJJJ-MM-DD, geldig tot en met die dag (UTC)
	MaxNodes int    `json:"max_nodes"`
}

var (
	ErrNoPublicKey = errors.New("geen publieke sleutel: stel APP_LICENSE_PUBKEY in (hex)")
	ErrFormat      = errors.New("de licentiesleutel heeft niet de vorm payload.handtekening")
	ErrSignature   = errors.New("de handtekening van de licentiesleutel klopt niet")
	ErrExpired     = errors.New("de licentiesleutel is verlopen")
	ErrInvalid     = errors.New("de licentiesleutel bevat ongeldige gegevens")
	ErrNoLicense   = errors.New("er is geen licentiesleutel opgeslagen")
	ErrStore       = errors.New("de licentiesleutel kon niet worden opgeslagen of gelezen")
)
