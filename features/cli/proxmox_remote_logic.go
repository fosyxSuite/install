package cli

import (
	"context"
	"errors"
	"fmt"
	"fosyxinstaller/features/hostkeys"
	"fosyxinstaller/platform"
	"strings"
	"unicode"
)

// parseSSHTarget splitst "user@adres" in (user, adres). Zonder "@" is de user "root".
// Het adres mag een poort bevatten ("192.0.2.10:2222") en een IPv6-adres tussen [ ].
// Fout (gewone error) bij een lege user vóór "@", een leeg adres of witruimte in de invoer.
// Voorbeelden: "root@192.0.2.10" -> ("root","192.0.2.10"); "10.0.0.5" -> ("root","10.0.0.5").
func parseSSHTarget(s string) (user, addr string, err error) {
	if strings.IndexFunc(s, unicode.IsSpace) >= 0 {
		return "", "", errors.New("ssh-doel bevat witruimte")
	}
	user, addr = "root", s
	if i := strings.LastIndex(s, "@"); i >= 0 {
		user, addr = s[:i], s[i+1:]
		if user == "" {
			return "", "", errors.New("ssh-doel: lege gebruiker vóór @")
		}
	}
	if addr == "" {
		return "", "", errors.New("ssh-doel: leeg adres")
	}
	return user, addr, nil
}

// saveRemoteHostKey bewaart de bevestigde hostsleutel fp ("SHA256:...") van host name in SQLite.
// Neem het opslaan over uit confirmAndSave in features/cli/host_trust.go (hostkeys-repository,
// geopend op dbPath); een reeds bewaarde gelijke sleutel is geen fout. Geef geen geheimen in fouten.
func saveRemoteHostKey(ctx context.Context, dbPath, name, fp string) error {
	db, err := platform.OpenDB("sqlite:" + dbPath)
	if err != nil {
		return fmt.Errorf("hostsleutel opslaan: %w", err)
	}
	defer db.Close()
	if err := platform.Migrate(db); err != nil {
		return fmt.Errorf("hostsleutel opslaan: %w", err)
	}
	repo := hostkeys.NewRepository(db, nil)
	if err := repo.Save(ctx, name, fp); err != nil {
		return fmt.Errorf("hostsleutel opslaan: %w", err)
	}
	return nil
}
