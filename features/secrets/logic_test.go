package secrets

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/hex"
	"strings"
	"testing"
)

func TestParseMasterKey(t *testing.T) {
	var key [masterKeySize]byte
	copy(key[:], bytes.Repeat([]byte{0xab}, len(key)))
	shortKey := []byte("gevoelig-kort")

	tests := []struct {
		name      string
		value     string
		wantError bool
	}{
		{name: "hex", value: hex.EncodeToString(key[:])},
		{name: "hex hoofdletters", value: strings.ToUpper(hex.EncodeToString(key[:]))},
		{name: "base64 met padding", value: base64.StdEncoding.EncodeToString(key[:])},
		{name: "base64 zonder padding", value: base64.RawStdEncoding.EncodeToString(key[:])},
		{name: "te korte base64", value: base64.StdEncoding.EncodeToString(shortKey), wantError: true},
		{name: "te lange hex", value: hex.EncodeToString(bytes.Repeat([]byte{0xab}, 33)), wantError: true},
		{name: "ongeldige tekens", value: "gevoelig!fragment", wantError: true},
		{name: "leeg", wantError: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseMasterKey(tt.value)
			if !tt.wantError {
				if err != nil || got != key {
					t.Fatal("geldige codering leverde de verwachte sleutel niet op")
				}
				return
			}
			if err == nil || got != ([masterKeySize]byte{}) {
				t.Fatal("ongeldige codering moet een fout en de nulsleutel opleveren")
			}
			message := err.Error()
			if !strings.Contains(message, "APP_MASTER_KEY") || !strings.Contains(message, "32 bytes") {
				t.Fatal("de fout moet de variabele en de vereiste sleutellengte noemen")
			}
			if strings.Contains(message, "gevoelig") || (tt.value != "" && strings.Contains(message, tt.value)) {
				t.Fatal("de fout bevat sleutelgegevens")
			}
		})
	}
}

func TestValidateName(t *testing.T) {
	tests := []struct {
		name string
		ok   bool
	}{
		{name: "Proxmox.api_token-2", ok: true},
		{name: "x", ok: true},
		{name: "2", ok: true},
		{name: ""},
		{name: "."},
		{name: ".."},
		{name: " twee"},
		{name: "map/sleutel"},
		{name: `map\sleutel`},
		{name: "sleutel\n"},
		{name: "sleutelé"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := ValidateName(tt.name); (err == nil) != tt.ok {
				t.Fatal("naamvalidatie gaf een onverwachte uitkomst")
			}
		})
	}
}

func TestGCMMessageFormat(t *testing.T) {
	key := [masterKeySize]byte{0: 42, 31: 19}
	block, err := aes.NewCipher(key[:])
	if err != nil {
		t.Fatal("kon referentiecipher niet maken")
	}
	reference, err := cipher.NewGCM(block)
	if err != nil {
		t.Fatal("kon referentie-GCM niet maken")
	}
	aead, err := newGCM(key)
	if err != nil {
		t.Fatal("kon AES-256-GCM niet maken")
	}
	nonce := bytes.Repeat([]byte{7}, reference.NonceSize())

	tests := []struct {
		name      string
		plaintext []byte
	}{
		{name: "tekst", plaintext: []byte("geheim")},
		{name: "leeg"},
		{name: "binaire bytes", plaintext: []byte{0, 0xff, 0x80}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want := append(bytes.Clone(nonce), reference.Seal(nil, nonce, tt.plaintext, nil)...)
			got, err := seal(aead, nonce, tt.plaintext)
			if err != nil || !bytes.Equal(got, want) {
				t.Fatal("verwacht nonce gevolgd door standaard GCM-ciphertekst met tag")
			}
			plaintext, err := open(aead, want)
			if err != nil || !bytes.Equal(plaintext, tt.plaintext) {
				t.Fatal("standaard GCM-bericht werd niet correct ontsleuteld")
			}
		})
	}

	t.Run("verkeerde noncelengte", func(t *testing.T) {
		if got, err := seal(aead, nil, []byte("geheim")); got != nil || err == nil {
			t.Fatal("een ontbrekende nonce moet een fout zonder uitvoer opleveren")
		}
	})
}
