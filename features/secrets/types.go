package secrets

import (
	"crypto/cipher"
	"errors"
	"time"
)

const (
	masterKeySize = 32
	masterKeyFile = "master.key"
)

// ErrSecretNotFound geeft aan dat er voor een geldige naam geen geheim bestaat.
var ErrSecretNotFound = errors.New("geheim niet gevonden")

var (
	errInvalidMasterKey = errors.New("APP_MASTER_KEY moet een hex- of base64-sleutel van 32 bytes bevatten")
	errInvalidName      = errors.New("gebruik voor een geheimnaam letters A-Z, cijfers, punten, koppeltekens of underscores, met uitzondering van . en ..")
	errCipher           = errors.New("AES-GCM kon niet worden ingesteld")
	errEncrypt          = errors.New("het geheim kon niet worden versleuteld")
	errDecrypt          = errors.New("het geheim kon niet worden ontsleuteld")
	errDataDir          = errors.New("de gegevensmap voor de hoofdsleutel is niet beschikbaar")
	errReadKeyFile      = errors.New("master.key moet een regulier bestand met 32 bytes en op Unix modus 0600 zijn")
	errCreateKeyFile    = errors.New("master.key kon niet veilig worden aangemaakt in de gegevensmap")
	errWriteSecret      = errors.New("het geheim kon niet worden opgeslagen")
	errReadSecret       = errors.New("het geheim kon niet worden opgehaald")
	errListSecrets      = errors.New("de geheimnamen konden niet worden opgehaald")
)

// Service versleutelt en ontsleutelt geheimen met de hoofdsleutel van NewService.
type Service struct {
	aead cipher.AEAD
}

// SecretMetadata bevat de gegevens die List per geheim teruggeeft.
type SecretMetadata struct {
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}
