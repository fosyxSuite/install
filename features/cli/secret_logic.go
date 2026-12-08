package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"fosyxinstaller/features/secrets"
)

// Bronnen waaruit een geheim gelezen wordt.
const (
	secretFromStdin = "stdin"
	secretFromFile  = "file"
	secretFromEnv   = "env"
)

// errSecretUsage is de fout voor verkeerd gebruik van 'secret set'. De tekst
// bevat bewust GEEN argumenten, zodat een per ongeluk meegegeven geheim niet
// in een foutmelding terechtkomt.
var errSecretUsage = errors.New("ongeldig gebruik van secret set")

// errSecretRead is de fout als het geheim niet gelezen kan worden of leeg is.
var errSecretRead = errors.New("geheim lezen mislukt")

// secretSetArgs is het resultaat van het ontleden van de argumenten van 'secret set'.
type secretSetArgs struct {
	Name   string // naam van het geheim
	Source string // secretFromStdin, secretFromFile of secretFromEnv
	Path   string // bestandspad (file) of naam van de omgevingsvariabele (env); leeg bij stdin
}

// parseSecretSetArgs ontleedt de argumenten NA 'secret set' (volgorde vrij).
//
// Toegestaan: precies één naam (positioneel, geldig volgens secrets.ValidateName)
// en precies één bron: het losse argument "-" (stdin), "--file PAD" of
// "--file=PAD", "--env VAR" of "--env=VAR" (waarde mag niet leeg zijn).
// Alles anders geeft errSecretUsage (zonder de argumenten in de fout te noemen):
// geen naam, geen bron, twee bronnen, een tweede positioneel argument (dat zou
// een geheim als argument kunnen zijn), elke andere optie die met "-" begint
// (zoals --value), of een ontbrekende waarde achter --file/--env.
func parseSecretSetArgs(args []string) (secretSetArgs, error) {
	var res secretSetArgs
	named := false
	setSource := func(source, path string) bool {
		if res.Source != "" {
			return false
		}
		res.Source, res.Path = source, path
		return true
	}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		ok := true
		switch {
		case arg == "-":
			ok = setSource(secretFromStdin, "")
		case arg == "--file" || arg == "--env":
			if i+1 >= len(args) || args[i+1] == "" {
				return secretSetArgs{}, errSecretUsage
			}
			i++
			ok = setSource(strings.TrimPrefix(arg, "--"), args[i])
		case strings.HasPrefix(arg, "--file="):
			v := strings.TrimPrefix(arg, "--file=")
			ok = v != "" && setSource(secretFromFile, v)
		case strings.HasPrefix(arg, "--env="):
			v := strings.TrimPrefix(arg, "--env=")
			ok = v != "" && setSource(secretFromEnv, v)
		case strings.HasPrefix(arg, "-"):
			ok = false
		default:
			if named {
				ok = false
			} else {
				named = true
				res.Name = arg
			}
		}
		if !ok {
			return secretSetArgs{}, errSecretUsage
		}
	}
	if !named || res.Source == "" || secrets.ValidateName(res.Name) != nil {
		return secretSetArgs{}, errSecretUsage
	}
	return res, nil
}

// readSecretValue leest het geheim uit de bron in 'in': stdin (volledig lezen),
// het bestand in.Path of de omgevingsvariabele in.Path via getenv.
// Verwijder precies één afsluitende "\n" of "\r\n"; verder blijft de waarde
// ongewijzigd (ook meerdere regels). Een lege waarde (na verwijderen), een
// onleesbaar bestand of een niet-gezette variabele geeft errSecretRead; de fout
// bevat nooit de waarde.
func readSecretValue(in secretSetArgs, stdin io.Reader, getenv func(string) string) ([]byte, error) {
	var data []byte
	var err error
	switch in.Source {
	case secretFromStdin:
		data, err = io.ReadAll(stdin)
	case secretFromFile:
		data, err = os.ReadFile(in.Path)
	case secretFromEnv:
		data = []byte(getenv(in.Path))
	default:
		err = errSecretRead
	}
	if err != nil {
		return nil, errSecretRead
	}
	switch {
	case len(data) >= 2 && data[len(data)-2] == '\r' && data[len(data)-1] == '\n':
		data = data[:len(data)-2]
	case len(data) >= 1 && data[len(data)-1] == '\n':
		data = data[:len(data)-1]
	}
	if len(data) == 0 {
		return nil, errSecretRead
	}
	return data, nil
}

// formatSecretList maakt de tabel voor 'secret list' (zonder waarden).
// Bij een lege lijst: msg["secretNone"] + "\n". Anders een kopregel met
// msg["secretName"] en msg["secretCreated"], daarna per geheim een regel met
// de naam en de aanmaakdatum als "2006-01-02 15:04" (UTC). De kolommen zijn
// uitgelijnd: de naamkolom is zo breed als de langste naam (of kopnaam) plus
// twee spaties. Elke regel eindigt op "\n" en heeft geen overbodige spaties aan het einde.
func formatSecretList(items []secrets.SecretMetadata, msg messages) string {
	if len(items) == 0 {
		return msg["secretNone"] + "\n"
	}

	maxLen := len(msg["secretName"])
	for _, s := range items {
		if l := len(s.Name); l > maxLen {
			maxLen = l
		}
	}
	width := maxLen + 2

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("%-*s%s\n", width, msg["secretName"], msg["secretCreated"]))
	for _, s := range items {
		sb.WriteString(fmt.Sprintf("%-*s%s\n", width, s.Name, s.CreatedAt.UTC().Format("2006-01-02 15:04")))
	}
	return sb.String()
}
