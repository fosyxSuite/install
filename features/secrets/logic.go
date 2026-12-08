package secrets

// Sleuteldecodering, naamvalidatie en het nonce-prefixformaat van AES-256-GCM zijn nu geïmplementeerd.
import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/hex"
)

// ParseMasterKey decodeert de waarde van APP_MASTER_KEY. Probeer hex en
// standaard-base64 met of zonder padding. Accepteer alleen exact 32
// gedecodeerde bytes. Geef bij ongeldige invoer de nulsleutel en
// errInvalidMasterKey, zonder details van de decoder.
func ParseMasterKey(value string) ([masterKeySize]byte, error) {
	var key [masterKeySize]byte
	decoders := [...]func(string) ([]byte, error){
		hex.DecodeString,
		base64.StdEncoding.DecodeString,
		base64.RawStdEncoding.DecodeString,
	}
	for _, decode := range decoders {
		decoded, err := decode(value)
		if err == nil && len(decoded) == masterKeySize {
			copy(key[:], decoded)
			return key, nil
		}
	}
	return key, errInvalidMasterKey
}

// ValidateName accepteert een of meer ASCII-letters, cijfers, punten,
// koppeltekens of underscores. Weiger "." en ".." en geef bij ongeldige
// invoer errInvalidName zonder de ingevoerde naam.
func ValidateName(name string) error {
	switch name {
	case "", ".", "..":
		return errInvalidName
	}
	for _, b := range name {
		switch {
		case b >= 'A' && b <= 'Z',
			b >= 'a' && b <= 'z',
			b >= '0' && b <= '9',
			b == '.', b == '-', b == '_':
		default:
			return errInvalidName
		}
	}
	return nil
}

// newGCM maakt met aes.NewCipher en cipher.NewGCM een AES-256-GCM-cipher.
// Zet eventuele bibliotheekfouten om naar errCipher.
func newGCM(key [masterKeySize]byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, errCipher
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, errCipher
	}
	return aead, nil
}

// seal geeft een nieuwe bytebuffer met de nonce gevolgd door de uitvoer
// van GCM Seal, zonder extra geauthenticeerde data. Gebruik de meegegeven
// nonce en verander de invoerbuffers niet. Geef errEncrypt als de nonce
// niet precies aead.NonceSize() bytes lang is.
func seal(aead cipher.AEAD, nonce, plaintext []byte) ([]byte, error) {
	if aead == nil || len(nonce) != aead.NonceSize() {
		return nil, errEncrypt
	}
	message := make([]byte, len(nonce), len(nonce)+len(plaintext)+aead.Overhead())
	copy(message, nonce)
	return aead.Seal(message, nonce, plaintext, nil), nil
}

// open controleert vóór het splitsen of het bericht minstens de nonce
// en de GCM-tag bevat. Ontsleutel daarna met GCM Open en zonder extra
// geauthenticeerde data. Geef nil en errDecrypt bij iedere ongeldige invoer
// of authenticatiefout. Verander de invoerbuffer niet.
func open(aead cipher.AEAD, ciphertext []byte) ([]byte, error) {
	if aead == nil {
		return nil, errDecrypt
	}
	nonceSize := aead.NonceSize()
	if len(ciphertext) < nonceSize+aead.Overhead() {
		return nil, errDecrypt
	}
	plaintext, err := aead.Open(nil, ciphertext[:nonceSize], ciphertext[nonceSize:], nil)
	if err != nil {
		return nil, errDecrypt
	}
	return plaintext, nil
}
