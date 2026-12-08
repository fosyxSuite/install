package secrets

// De service geeft een ingestelde APP_MASTER_KEY voorrang en maakt voor elke versleuteling een nieuwe nonce aan.
import (
	"crypto/rand"
	"os"
)

// NewService gebruikt os.LookupEnv voor APP_MASTER_KEY. Een aanwezige,
// lege of ongeldige waarde levert de fout van ParseMasterKey op. Alleen
// bij afwezigheid van de variabele wordt de sleutel van schijf geladen.
// Maak na het laden de cipher met newGCM en bewaar die in de service.
func NewService() (*Service, error) {
	var key [masterKeySize]byte
	var err error
	if value, present := os.LookupEnv("APP_MASTER_KEY"); present {
		key, err = ParseMasterKey(value)
	} else {
		key, err = loadFileMasterKey()
	}
	if err != nil {
		return nil, err
	}

	aead, err := newGCM(key)
	if err != nil {
		return nil, err
	}
	return &Service{aead: aead}, nil
}

// Encrypt gebruikt voor elke aanroep crypto/rand om een nieuwe nonce
// van s.aead.NonceSize() bytes te vullen en geeft die door aan seal.
// Geef nil en errEncrypt bij een onbruikbare service of een toevalsfout.
func (s *Service) Encrypt(plaintext []byte) ([]byte, error) {
	if s == nil || s.aead == nil {
		return nil, errEncrypt
	}
	nonce := make([]byte, s.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, errEncrypt
	}
	return seal(s.aead, nonce, plaintext)
}

// Decrypt geeft het bericht door aan open. Geef nil en errDecrypt
// als de service nil of ongeïnitialiseerd is.
func (s *Service) Decrypt(ciphertext []byte) ([]byte, error) {
	if s == nil || s.aead == nil {
		return nil, errDecrypt
	}
	return open(s.aead, ciphertext)
}
