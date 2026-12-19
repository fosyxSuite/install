package cli

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"strings"
)

func randReader() io.Reader { return rand.Reader }

// autoTokenEligible: waar als de install zelf een tijdelijk token moet maken. Voorwaarden (allemaal):
// adapterName is niet "fake" (leeg = echte adapter); secret == ""; args bevatten geen vlag
// --address of --token-id (ook niet als --token-id=waarde; gebruik flagName uit install_dispatch.go);
// isRoot en hasPveum zijn waar; args bevatten --config, --resume of --restart (installHasInput-logica
// op args; FOSYX_INSTALL_RESUME=1 telt ook). Puur: lees geen omgeving behalve via installHasInput.
func autoTokenEligible(args []string, secret, adapterName string, isRoot, hasPveum bool) bool {
	if adapterName == "fake" || secret != "" || !isRoot || !hasPveum {
		return false
	}
	for _, a := range args {
		switch flagName(a) {
		case "address", "token-id":
			return false
		}
	}
	return installHasInput(args)
}

// parseAutoTokenSecret haalt het geheim ("value") uit de JSON-uitvoer van
// `pveum user token add ... --output-format json` ({"full-tokenid":"root@pam!naam","info":{...},"value":"uuid"}).
// Lege of ongeldige uitvoer, of lege value: een fout die de uitvoer NIET bevat (geheim!).
func parseAutoTokenSecret(stdout string) (string, error) {
	if strings.TrimSpace(stdout) == "" {
		return "", errors.New("tokenuitvoer is leeg")
	}
	var out struct {
		Value string `json:"value"`
	}
	if err := json.Unmarshal([]byte(stdout), &out); err != nil {
		return "", errors.New("tokenuitvoer is geen geldige JSON")
	}
	if strings.TrimSpace(out.Value) == "" {
		return "", errors.New("tokenuitvoer bevat geen geheim (value ontbreekt)")
	}
	return out.Value, nil
}

// certFingerprintFromPEM decodeert het eerste CERTIFICATE-blok (encoding/pem) en geeft
// fingerprintOfDER(block.Bytes). Geen blok: een leesbare fout.
func certFingerprintFromPEM(pemBytes []byte) (string, error) {
	rest := pemBytes
	for {
		var block *pem.Block
		block, rest = pem.Decode(rest)
		if block == nil {
			return "", errors.New("geen CERTIFICATE-blok gevonden in PEM-gegevens")
		}
		if block.Type == "CERTIFICATE" {
			return fingerprintOfDER(block.Bytes), nil
		}
	}
}

// localCertFingerprint geeft de SHA-256-vingerafdruk van het pveproxy-certificaat: eerst
// env.ReadFile(autoTokenCertFile) + certFingerprintFromPEM; lukt dat niet, dan
// env.Dial(ctx, "127.0.0.1:8006") + fingerprintOfDER. Beide mislukt: fout met beide oorzaken.
func localCertFingerprint(ctx context.Context, env localHost) (string, error) {
	pemBytes, readErr := env.ReadFile(autoTokenCertFile)
	if readErr == nil {
		fp, err := certFingerprintFromPEM(pemBytes)
		if err == nil {
			return fp, nil
		}
		readErr = err
	}
	der, dialErr := env.Dial(ctx, autoTokenAddress+":"+autoTokenPort)
	if dialErr == nil {
		if len(der) == 0 {
			dialErr = errors.New("leeg certificaat ontvangen")
		} else {
			return fingerprintOfDER(der), nil
		}
	}
	return "", fmt.Errorf("vingerafdruk van het pveproxy-certificaat niet te bepalen: bestand %s: %v; verbinding 127.0.0.1:8006: %v", autoTokenCertFile, readErr, dialErr)
}

// createLocalToken maakt het tijdelijke token: 8 bytes uit env.Rand (io.ReadFull) -> autoTokenName;
// node = env.Hostname(); eerst de vingerafdruk (localCertFingerprint, zodat een fout geen token achterlaat);
// dan env.Run(ctx, autoTokenAddArgv(name)): fout of ExitCode != 0 geeft een fout met de stderr
// (geen stdout). Geheim via parseAutoTokenSecret. Zodra het geheim bekend is: addSecret(geheim) aanroepen.
// Mislukt iets ná het aanmaken van het token (bv. parse), roep dan removeLocalToken aan.
// ID = autoTokenUser + "!" + name.
func createLocalToken(ctx context.Context, env localHost, addSecret func(...string)) (localToken, error) {
	random := make([]byte, 8)
	if _, err := io.ReadFull(env.Rand, random); err != nil {
		return localToken{}, fmt.Errorf("willekeurige tokennaam niet te maken: %v", err)
	}
	name := autoTokenName(random)

	node, err := env.Hostname()
	if err != nil {
		return localToken{}, fmt.Errorf("hostnaam niet te bepalen: %v", err)
	}

	fp, err := localCertFingerprint(ctx, env)
	if err != nil {
		return localToken{}, err
	}

	res, err := env.Run(ctx, autoTokenAddArgv(name))
	if err != nil || res.ExitCode != 0 {
		detail := strings.TrimSpace(res.Stderr)
		if detail == "" && err != nil {
			detail = err.Error()
		}
		if detail == "" {
			detail = fmt.Sprintf("exitcode %d", res.ExitCode)
		}
		return localToken{}, fmt.Errorf("token aanmaken mislukt: %s", detail)
	}

	secret, err := parseAutoTokenSecret(res.Stdout)
	if err != nil {
		removeLocalToken(ctx, env, name)
		return localToken{}, err
	}
	addSecret(secret)

	return localToken{
		Name:        name,
		ID:          autoTokenUser + "!" + name,
		Secret:      secret,
		Node:        node,
		Fingerprint: fp,
	}, nil
}

// removeLocalToken voert env.Run(ctx, autoTokenRemoveArgv(name)) uit en negeert elke fout en uitkomst
// (opruimen mag de uitkomst van de install niet veranderen). Geen uitvoer.
func removeLocalToken(ctx context.Context, env localHost, name string) {
	_, _ = env.Run(ctx, autoTokenRemoveArgv(name))
}
