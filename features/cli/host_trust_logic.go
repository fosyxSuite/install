package cli

import "errors"

// trustArgs zijn de argumenten van 'host trust'.
type trustArgs struct {
	Name        string // hostnaam (verplicht)
	Address     string // --address; leeg = gebruik de naam als adres
	Fingerprint string // --hostkey-fingerprint; leeg = niet opgegeven
}

// parseTrustArgs leest `NAAM [--address A] [--hostkey-fingerprint SHA256:...]`.
// Vlaggen mogen voor of na de naam staan en als `--vlag waarde` of `--vlag=waarde`.
// Fout (gewone error) bij: onbekende vlag, vlag zonder waarde of met lege waarde,
// geen naam, of meer dan één naam. De waarden worden niet gevalideerd of genormaliseerd.
func parseTrustArgs(args []string) (trustArgs, error) {
	var res trustArgs
	var names []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if len(a) < 2 || a[:2] != "--" {
			names = append(names, a)
			continue
		}
		flag, val, hasEq := a, "", false
		for j := 0; j < len(a); j++ {
			if a[j] == '=' {
				flag, val, hasEq = a[:j], a[j+1:], true
				break
			}
		}
		if !hasEq {
			if i+1 >= len(args) {
				return trustArgs{}, errTrustArgs("vlag zonder waarde: " + flag)
			}
			i++
			val = args[i]
		}
		if val == "" {
			return trustArgs{}, errTrustArgs("lege waarde voor " + flag)
		}
		switch flag {
		case "--address":
			res.Address = val
		case "--hostkey-fingerprint":
			res.Fingerprint = val
		default:
			return trustArgs{}, errTrustArgs("onbekende vlag: " + flag)
		}
	}
	if len(names) != 1 {
		return trustArgs{}, errTrustArgs("precies één hostnaam verwacht")
	}
	res.Name = names[0]
	return res, nil
}

// errTrustArgs maakt een eenvoudige fout met een beschrijving.
func errTrustArgs(msg string) error {
	return errors.New("host trust: " + msg)
}
