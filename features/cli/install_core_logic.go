package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"fosyxinstaller/features/secrets"
)

// adminPasswordFile is de bestandsnaam in de datamap met het versleutelde beheerderswachtwoord.
const adminPasswordFile = "admin-password.enc"

// adminPasswordNote houdt bij wat er na een geslaagde stap 'core' over het
// beheerderswachtwoord gemeld moet worden. Password en Path worden door withCore
// gevuld, alleen als het wachtwoord gegenereerd is en de stap 'core' in deze run
// slaagde. Het wachtwoord zelf wordt nooit getoond. CoreIPv4 (door withCore gezet)
// geeft het IPv4-adres van de Core-container voor het slotoverzicht (nil = onbekend).
type adminPasswordNote struct {
	Password string
	Path     string
	CoreIPv4 func(ctx context.Context) (string, error)
}

// formatAdminPasswordNote geeft de regel voor stdout: alleen een verwijzing naar Path,
// het wachtwoord staat er nooit in. Zonder Password: "".
func formatAdminPasswordNote(n adminPasswordNote) string {
	if n.Password == "" {
		return ""
	}
	return fmt.Sprintf("Beheerderswachtwoord: gegenereerd en versleuteld bewaard in %s\n", n.Path)
}

// adminPasswordSource zet een wachtwoordverwijzing uit de configuratie om in een bron:
// "env:NAAM" geeft {Env: NAAM}, "file:PAD" geeft {File: PAD}. Elke andere waarde
// (leeg, "secret:...") geeft een lege bron: het wachtwoord wordt dan gegenereerd.
func adminPasswordSource(ref string) secrets.AdminPasswordSource {
	if strings.HasPrefix(ref, "env:") {
		return secrets.AdminPasswordSource{Env: strings.TrimPrefix(ref, "env:")}
	}
	if strings.HasPrefix(ref, "file:") {
		return secrets.AdminPasswordSource{File: strings.TrimPrefix(ref, "file:")}
	}
	return secrets.AdminPasswordSource{}
}

// resolveCorePassword bepaalt het beheerderswachtwoord voor de stap 'core'.
//  1. src := adminPasswordSource(ref).
//  2. Is src leeg: bestaat storePath al, dan is het wachtwoord van een eerdere run:
//     secrets.RevealAdminPassword(svc, storePath) geeft (ww, true, nil); een andere fout
//     dan secrets.ErrAdminPasswordNotFound (errors.Is) wordt teruggegeven.
//  3. Anders secrets.ResolveAdminPassword(svc, src, storePath, getenv, readFile): geeft
//     bij een waarde uit de bron generated=false (niets bewaard), anders een nieuw wachtwoord
//     dat versleuteld in storePath staat (generated=true).
//
// Foutmeldingen bevatten het wachtwoord nooit.
func resolveCorePassword(svc *secrets.Service, ref, storePath string, getenv func(string) string, readFile func(string) ([]byte, error)) (password string, generated bool, err error) {
	src := adminPasswordSource(ref)
	if src == (secrets.AdminPasswordSource{}) {
		if _, statErr := os.Stat(storePath); statErr == nil {
			ww, revealErr := secrets.RevealAdminPassword(svc, storePath)
			if revealErr == nil {
				return ww, true, nil
			}
			if !errors.Is(revealErr, secrets.ErrAdminPasswordNotFound) {
				return "", false, revealErr
			}
		} else if !os.IsNotExist(statErr) {
			return "", false, statErr
		}
	}
	return secrets.ResolveAdminPassword(svc, src, storePath, getenv, readFile)
}
