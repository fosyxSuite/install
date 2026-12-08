package cli

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"fosyxinstaller/features/hosts"
)

// errHostUsage is de fout voor verkeerd gebruik van 'host add'. De tekst noemt bewust geen argumenten.
var errHostUsage = errors.New("ongeldig gebruik van host add")

// hostAddArgs is het resultaat van parseHostAddArgs.
type hostAddArgs struct {
	Name            string
	Address         string
	Port            int    // 8006 bij token, 22 bij ssh als --port ontbreekt
	TokenID         string // alleen bij token
	TokenSecretFile string // pad of "-" (stdin); alleen bij token
	SSHKey          string // pad of "-" (stdin); alleen bij ssh
}

// parseHostAddArgs ontleedt de argumenten NA 'host add' (volgorde vrij; ook --vlag=waarde).
// Vlaggen: --address, --port (1..65535), --token-id, --token-secret-file, --ssh-key. Precies één
// positionele naam. Auth: óf (--token-id én --token-secret-file) óf --ssh-key; niets, allebei of
// een half token-paar geeft errHostUsage. --address is verplicht. Elke andere vlag (zoals --token-secret)
// en elk tweede positioneel argument geeft errHostUsage (zonder het argument in de fout te noemen).
func parseHostAddArgs(args []string) (hostAddArgs, error) {
	known := map[string]bool{
		"address":           true,
		"port":              true,
		"token-id":          true,
		"token-secret-file": true,
		"ssh-key":           true,
	}
	vals := map[string]string{}
	var positional []string

	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "-" || !strings.HasPrefix(a, "-") {
			positional = append(positional, a)
			continue
		}
		if !strings.HasPrefix(a, "--") {
			return hostAddArgs{}, errHostUsage
		}
		name, value, hasValue := strings.Cut(strings.TrimPrefix(a, "--"), "=")
		if !known[name] {
			return hostAddArgs{}, errHostUsage
		}
		if !hasValue {
			if i+1 >= len(args) {
				return hostAddArgs{}, errHostUsage
			}
			i++
			value = args[i]
		}
		vals[name] = value
	}

	if len(positional) != 1 || positional[0] == "" {
		return hostAddArgs{}, errHostUsage
	}
	res := hostAddArgs{Name: positional[0]}

	res.Address = vals["address"]
	if res.Address == "" {
		return hostAddArgs{}, errHostUsage
	}

	tokenID := vals["token-id"]
	secretFile := vals["token-secret-file"]
	sshKey := vals["ssh-key"]
	hasToken := tokenID != "" || secretFile != ""

	switch {
	case sshKey != "" && hasToken:
		return hostAddArgs{}, errHostUsage
	case sshKey != "":
		res.SSHKey = sshKey
		res.Port = 22
	case tokenID != "" && secretFile != "":
		res.TokenID = tokenID
		res.TokenSecretFile = secretFile
		res.Port = 8006
	default:
		return hostAddArgs{}, errHostUsage
	}

	if portText, ok := vals["port"]; ok {
		port, err := strconv.Atoi(portText)
		if err != nil || port < 1 || port > 65535 {
			return hostAddArgs{}, errHostUsage
		}
		res.Port = port
	}

	return res, nil
}

// formatHostList maakt de tabel met kolommen msg["hostColName"], hostColAddress, hostColAuth (het
// AuthType van de host) en hostColStatus, uitgelijnd op de breedste cel (kolommen gescheiden door
// twee spaties, laatste kolom zonder opvulling), elke regel eindigend op "\n". Zonder hosts:
// msg["hostNone"]+"\n". Geeft nooit secret_name of token weer.
func formatHostList(items []hosts.Host, msg messages) string {
	if len(items) == 0 {
		return msg["hostNone"] + "\n"
	}

	header := []string{msg["hostColName"], msg["hostColAddress"], msg["hostColAuth"], msg["hostColStatus"]}
	rows := [][]string{header}
	for _, h := range items {
		rows = append(rows, []string{h.Name, h.Address, h.AuthType, h.Status})
	}

	widths := make([]int, len(header))
	for _, row := range rows {
		for i, cell := range row {
			if n := utf8.RuneCountInString(cell); n > widths[i] {
				widths[i] = n
			}
		}
	}

	var b strings.Builder
	for _, row := range rows {
		for i, cell := range row {
			if i == len(row)-1 {
				b.WriteString(cell)
				break
			}
			b.WriteString(cell)
			pad := widths[i] - utf8.RuneCountInString(cell)
			b.WriteString(strings.Repeat(" ", pad))
			b.WriteString("  ")
		}
		b.WriteString("\n")
	}
	return b.String()
}

// hostFailure zet een fout van hosts.Repository om in een gebruikerstekst (zonder "\n"):
// ErrHostLimit -> msg["hostLimit"]; ErrHostExists -> hostExists met naam (%q); ErrHostNotFound ->
// hostNotFound met naam; ErrInvalidHost -> hostInvalid met de fouttekst; al het andere ->
// msg["hostStore"]+" "+err.Error(). Gebruik errors.Is.
func hostFailure(err error, name string, msg messages) string {
	switch {
	case errors.Is(err, hosts.ErrHostLimit):
		return msg["hostLimit"]
	case errors.Is(err, hosts.ErrHostExists):
		return fmt.Sprintf(msg["hostExists"], name)
	case errors.Is(err, hosts.ErrHostNotFound):
		return fmt.Sprintf(msg["hostNotFound"], name)
	case errors.Is(err, hosts.ErrInvalidHost):
		return fmt.Sprintf(msg["hostInvalid"], err.Error())
	default:
		return msg["hostStore"] + " " + err.Error()
	}
}
