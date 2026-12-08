package secrets

import (
	"context"
	"crypto/rand"
	"errors"
)

// DBPasswordLength is de lengte van een gegenereerd databasewachtwoord.
const DBPasswordLength = 24

var (
	errEmptyInstallationID = errors.New("de installatie-id mag niet leeg zijn")
	errEmptyDBPassword     = errors.New("het databasewachtwoord mag niet leeg zijn")
)

// GenerateDBPassword maakt met crypto/rand een willekeurig wachtwoord van
// precies DBPasswordLength tekens uit een alfabet van letters en cijfers
// (a-z, A-Z, 0-9), zonder modulo-bias. Bij een toevalsfout komt een lege
// string en errEncrypt terug. Het wachtwoord wordt nergens gelogd.
func GenerateDBPassword() (string, error) {
	const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	const limit = 256 - 256%len(alphabet) // 248: grootste veelvoud van 62 dat past in een byte

	out := make([]byte, 0, DBPasswordLength)
	buf := make([]byte, DBPasswordLength*2)
	for len(out) < DBPasswordLength {
		if _, err := rand.Read(buf); err != nil {
			return "", errEncrypt
		}
		for _, b := range buf {
			if int(b) >= limit {
				continue
			}
			out = append(out, alphabet[int(b)%len(alphabet)])
			if len(out) == DBPasswordLength {
				break
			}
		}
	}
	return string(out), nil
}

// DBPasswordSecretName geeft de geheimnaam voor de installatie: "db-password." +
// installationID. Een lege installationID of ongeldige naam geeft een fout.
func DBPasswordSecretName(installationID string) (string, error) {
	if installationID == "" {
		return "", errInvalidName
	}
	name := "db-password." + installationID
	if err := ValidateName(name); err != nil {
		return "", err
	}
	return name, nil
}

// SetDBPassword bewaart het wachtwoord versleuteld (via r.Set, AES-256-GCM)
// onder DBPasswordSecretName(installationID). Een leeg wachtwoord of lege
// installatie-id geeft een fout. De foutmeldingen bevatten het wachtwoord nooit.
func (r *Repository) SetDBPassword(ctx context.Context, installationID, password string) error {
	if installationID == "" {
		return errEmptyInstallationID
	}
	if password == "" {
		return errEmptyDBPassword
	}
	name, err := DBPasswordSecretName(installationID)
	if err != nil {
		return err
	}
	return r.Set(ctx, name, []byte(password))
}

// GetDBPassword leest en ontsleutelt het wachtwoord van de installatie via
// r.Reveal. Ontbreekt het, dan komt ErrSecretNotFound terug.
func (r *Repository) GetDBPassword(ctx context.Context, installationID string) (string, error) {
	name, err := DBPasswordSecretName(installationID)
	if err != nil {
		return "", err
	}
	value, err := r.Reveal(ctx, name)
	if err != nil {
		return "", err
	}
	return string(value), nil
}
