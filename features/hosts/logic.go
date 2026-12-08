package hosts

import (
	"fmt"
	"fosyxinstaller/features/secrets"
	"strings"
)

// SecretName geeft de naam van het geheim in de versleutelde opslag: host-<naam>-<auth>.
func SecretName(name, authType string) string {
	return "host-" + name + "-" + authType
}

// ValidateHost controleert de invoer van Add en geeft anders een fout die ErrInvalidHost omwikkelt
// (fmt.Errorf("%w: <reden>", ErrInvalidHost)); de reden noemt nooit het geheim.
// Regels: Name geldig volgens secrets.ValidateName (de naam wordt deel van de geheimnaam);
// Address niet leeg en zonder spaties; Port 1..65535; AuthType AuthToken of AuthSSH;
// bij AuthToken is TokenID niet leeg; Secret is nooit leeg (ook niet bij AuthSSH).
func ValidateHost(in AddInput) error {
	if err := secrets.ValidateName(in.Name); err != nil {
		return fmt.Errorf("%w: ongeldige naam %q", ErrInvalidHost, in.Name)
	}
	if in.Address == "" {
		return fmt.Errorf("%w: adres is leeg", ErrInvalidHost)
	}
	if strings.ContainsAny(in.Address, " \t\r\n\v\f") {
		return fmt.Errorf("%w: adres bevat spaties", ErrInvalidHost)
	}
	if in.Port < 1 || in.Port > 65535 {
		return fmt.Errorf("%w: poort %d valt buiten 1..65535", ErrInvalidHost, in.Port)
	}
	switch in.AuthType {
	case AuthToken:
		if in.TokenID == "" {
			return fmt.Errorf("%w: token-id ontbreekt bij tokenauthenticatie", ErrInvalidHost)
		}
	case AuthSSH:
	default:
		return fmt.Errorf("%w: onbekend authenticatietype %q", ErrInvalidHost, in.AuthType)
	}
	if len(in.Secret) == 0 {
		return fmt.Errorf("%w: waarde van de sleutel of token ontbreekt", ErrInvalidHost)
	}
	return nil
}
