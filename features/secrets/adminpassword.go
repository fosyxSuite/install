package secrets

import (
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// AdminPasswordLength is de lengte van een gegenereerd beheerderswachtwoord.
const AdminPasswordLength = 24

// ErrAdminPasswordNotFound komt terug als het bestand met het bewaarde
// beheerderswachtwoord niet bestaat.
var ErrAdminPasswordNotFound = errors.New("beheerderswachtwoord niet gevonden")

// AdminPasswordSource geeft aan waar een beheerderswachtwoord vandaan komt.
// Env is de naam van een omgevingsvariabele, File een pad naar een bestand.
// Beide leeg betekent: geen geheimbron.
type AdminPasswordSource struct {
	Env  string
	File string
}

// GenerateAdminPassword maakt met crypto/rand een wachtwoord van
// AdminPasswordLength tekens uit a-z, A-Z, 0-9, zonder modulo-bias.
// Neem de aanpak over uit GenerateDBPassword in dbpassword.go. Bij een
// toevalsfout: "" en errEncrypt. Nooit loggen.
func GenerateAdminPassword() (string, error) {
	const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	const limit = 256 - 256%len(alphabet) // 248: grootste veelvoud van 62 dat past in een byte

	out := make([]byte, 0, AdminPasswordLength)
	buf := make([]byte, AdminPasswordLength*2)
	for len(out) < AdminPasswordLength {
		if _, err := rand.Read(buf); err != nil {
			return "", errEncrypt
		}
		for _, b := range buf {
			if int(b) >= limit {
				continue
			}
			out = append(out, alphabet[int(b)%len(alphabet)])
			if len(out) == AdminPasswordLength {
				break
			}
		}
	}
	return string(out), nil
}

// readAdminSource leest het wachtwoord uit de bron. Eerst Env (via getenv;
// niet-lege waarde wint), dan File (via readFile). Verwijder uit de waarde
// een afsluitende nieuwe regel (\n of \r\n) en geen andere witruimte.
// Geeft (wachtwoord, true, nil) als er een niet-lege waarde is,
// ("", false, nil) als de bron leeg is of de variabele niet gezet is,
// en een fout als File is opgegeven maar niet te lezen is (zonder inhoud in de fout).
func readAdminSource(src AdminPasswordSource, getenv func(string) string, readFile func(string) ([]byte, error)) (string, bool, error) {
	if src.Env != "" {
		if v := trimTrailingNewline(getenv(src.Env)); v != "" {
			return v, true, nil
		}
	}
	if src.File != "" {
		data, err := readFile(src.File)
		if err != nil {
			return "", false, errors.New("het beheerderswachtwoordbestand kon niet worden gelezen")
		}
		if v := trimTrailingNewline(string(data)); v != "" {
			return v, true, nil
		}
	}
	return "", false, nil
}

// trimTrailingNewline verwijdert precies één afsluitende \r\n of \n.
func trimTrailingNewline(s string) string {
	if strings.HasSuffix(s, "\r\n") {
		return s[:len(s)-2]
	}
	return strings.TrimSuffix(s, "\n")
}

// ResolveAdminPassword kiest het beheerderswachtwoord. Geeft readAdminSource
// een waarde, dan is dat het resultaat (generated=false) en wordt er niets
// gegenereerd of bewaard. Anders: GenerateAdminPassword, daarna
// storeAdminPassword(svc, storePath, ww) en generated=true. Mislukt het
// bewaren, dan is het resultaat ("", false, fout). Foutmeldingen bevatten het
// wachtwoord nooit.
func ResolveAdminPassword(svc *Service, src AdminPasswordSource, storePath string, getenv func(string) string, readFile func(string) ([]byte, error)) (password string, generated bool, err error) {
	value, found, err := readAdminSource(src, getenv, readFile)
	if err != nil {
		return "", false, err
	}
	if found {
		return value, false, nil
	}

	pw, err := GenerateAdminPassword()
	if err != nil {
		return "", false, err
	}
	if err := storeAdminPassword(svc, storePath, pw); err != nil {
		return "", false, err
	}
	return pw, true, nil
}

// storeAdminPassword versleutelt het wachtwoord met svc.Encrypt (AES-GCM,
// bestaande sleutel) en schrijft de ruwe bytes naar storePath met
// rechten 0600 (maak de map aan met 0700 indien nodig). Leeg wachtwoord of
// leeg pad geeft een fout.
func storeAdminPassword(svc *Service, storePath, password string) error {
	if svc == nil || storePath == "" || password == "" {
		return errWriteSecret
	}

	ciphertext, err := svc.Encrypt([]byte(password))
	if err != nil {
		return errEncrypt
	}

	dir := filepath.Dir(storePath)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return errWriteSecret
	}

	if err := os.WriteFile(storePath, ciphertext, 0o600); err != nil {
		return errWriteSecret
	}

	// os.WriteFile past de rechten niet aan op een bestaand bestand; forceer 0600.
	if err := os.Chmod(storePath, 0o600); err != nil {
		return errWriteSecret
	}

	return nil
}

// RevealAdminPassword leest storePath en ontsleutelt met svc.Decrypt.
// Bestaat het bestand niet: ErrAdminPasswordNotFound (errors.Is werkt).
// Een bestand dat niet ontsleuteld kan worden geeft de fout van Decrypt.
func RevealAdminPassword(svc *Service, storePath string) (string, error) {
	if svc == nil {
		return "", errDecrypt
	}

	ciphertext, err := os.ReadFile(storePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", ErrAdminPasswordNotFound
		}
		return "", errReadSecret
	}

	plaintext, err := svc.Decrypt(ciphertext)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}
