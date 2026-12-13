package cli

import (
	"context"
	"errors"
	"strings"

	"fosyxinstaller/features/adapters"
)

// wizardProxmox is wat de wizard van een echte Proxmox-client nodig heeft.
type wizardProxmox interface {
	adapters.ProxmoxClient
	adapters.NodeLister
}

// wizardConn is de verbinding die de wizard bij de echte adapter heeft opgebouwd.
// Secret komt nooit in een bestand, uitvoer of melding.
type wizardConn struct {
	Address string // adres of hostnaam zoals ingetypt
	Port    string // poort, standaard 8006
	TokenID string // standaard root@pam!fosyx, of het tijdelijke token van de login
	Secret  string
	CertFP  string // alleen gevuld als de admin na een certificaatfout een vingerafdruk gaf
	Node    string // gekozen node
	pm      wizardProxmox
}

const (
	wizardDefaultPort    = "8006"
	wizardDefaultTokenID = "root@pam!fosyx"
)

// wizardConnect bouwt een echte Proxmox-client voor rc; vervangbaar in tests.
var wizardConnect = func(rc adapters.RealConfig) (wizardProxmox, error) {
	kind, err := adapters.ParseAdapterKind("real")
	if err != nil {
		return nil, err
	}
	set, err := adapters.NewSet(kind, adapters.Scenario{}, rc)
	if err != nil {
		return nil, err
	}
	pm, ok := set.Proxmox.(wizardProxmox)
	if !ok {
		return nil, errWizardNoNodes
	}
	return pm, nil
}

// askWizardConnection vraagt: 'Adres van Proxmox (adres of hostnaam)', 'Poort' [8006]; daarna de
// authenticatie via wizardAuthenticate (bestaand token uit FOSYX_PVE_TOKEN gaat voor, anders inloggen met
// gebruikersnaam en wachtwoord en een tijdelijk token). Dan: nodes via wizardNodesFor. Een fatale fout
// (isWizardFatal) stopt direct; andere fouten: toon wizardConnMessage en vraag opnieuw (max. 3 pogingen).
// Een certificaatfout mag vragen om een SHA-256-vingerafdruk (CertFP). Bij succes: node kiezen met
// askWizardChoice en conn.pm zetten.
func askWizardConnection(ctx context.Context, w wizardIO) (wizardConn, error) {
	const maxAttempts = 3
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		addr, err := askWizardText(w, "Adres van Proxmox (adres of hostnaam)", "")
		if err != nil {
			return wizardConn{}, err
		}
		port, err := askWizardText(w, "Poort", wizardDefaultPort)
		if err != nil {
			return wizardConn{}, err
		}
		if addr == "" {
			if err := wizardPrompt(w, "Vul een adres of hostnaam in.\n"); err != nil {
				return wizardConn{}, err
			}
			continue
		}

		conn := wizardConn{Address: addr, Port: port}
		if err := wizardAuthenticate(ctx, w, &conn); err != nil {
			if isWizardFatal(err) {
				return wizardConn{}, err
			}
			if werr := wizardPrompt(w, wizardConnMessage(err, conn)+"\n"); werr != nil {
				return wizardConn{}, werr
			}
			continue
		}
		if w.out.redact != nil {
			w.out.redact.Add(conn.Secret)
		}

		nodes, err := wizardNodesFor(ctx, conn)
		if err != nil && isWizardCertErr(err) && conn.CertFP == "" {
			fp, err2 := askWizardText(w, "SHA-256-vingerafdruk van het certificaat (leeg = overslaan)", "")
			if err2 != nil {
				return wizardConn{}, err2
			}
			if fp != "" {
				conn.CertFP = fp
				nodes, err = wizardNodesFor(ctx, conn)
			}
		}
		if err != nil {
			if werr := wizardPrompt(w, wizardConnMessage(err, conn)+"\n"); werr != nil {
				return wizardConn{}, werr
			}
			continue
		}

		node, err := askWizardChoice(w, "Node:", nodes, nodes[0])
		if err != nil {
			return wizardConn{}, err
		}
		conn.Node = node
		pm, err := wizardConnect(wizardRC(conn, conn.Node))
		if err != nil {
			return wizardConn{}, errors.New(wizardConnMessage(err, conn))
		}
		conn.pm = pm
		return conn, nil
	}
	return wizardConn{}, errors.New("geen verbinding met Proxmox na 3 pogingen")
}

// wizardRC bouwt de RealConfig voor c en de gegeven node.
func wizardRC(c wizardConn, node string) adapters.RealConfig {
	return adapters.RealConfig{
		Address:         joinAddress(c.Address, c.Port),
		Node:            node,
		TokenID:         c.TokenID,
		Secret:          c.Secret,
		CertFingerprint: c.CertFP,
	}
}

// wizardNodesFor maakt een client voor c (node "pve") en vraagt de nodes op.
func wizardNodesFor(ctx context.Context, c wizardConn) ([]string, error) {
	pm, err := wizardConnect(wizardRC(c, "pve"))
	if err != nil {
		return nil, err
	}
	nodes, err := pm.Nodes(ctx)
	if err != nil {
		return nil, err
	}
	if len(nodes) == 0 {
		return nil, errWizardNoNodes
	}
	return nodes, nil
}

// isWizardCertErr is waar bij een certificaatfout (x509/unknown authority).
func isWizardCertErr(err error) bool {
	lower := strings.ToLower(err.Error())
	return strings.Contains(lower, "x509") || strings.Contains(lower, "unknown authority") || strings.Contains(lower, "certificate")
}

// wizardConnMessage maakt een leesbare Nederlandse melding van een verbindingsfout: onbereikbaar (adres/poort
// controleren), status 401 (token-id of geheim onjuist), 403 (token heeft te weinig rechten), certificaat
// (niet vertrouwd), anders de fouttekst. Vervang het geheim (conn.Secret, indien niet leeg) in de tekst door "***".
func wizardConnMessage(err error, conn wizardConn) string {
	if err == nil {
		return ""
	}
	raw := err.Error()
	lower := strings.ToLower(raw)

	var msg string
	switch {
	case strings.Contains(lower, "x509") || strings.Contains(lower, "certificate") || strings.Contains(lower, "unknown authority"):
		msg = "Het certificaat van de server is niet vertrouwd; controleer de vingerafdruk van het certificaat."
	case strings.Contains(lower, "status 401"):
		msg = "Authenticatie mislukt (401): controleer het token-id en het geheim."
	case strings.Contains(lower, "status 403"):
		msg = "Het token heeft onvoldoende rechten (403): controleer de rechten van het API-token."
	case strings.Contains(lower, "connection refused") || strings.Contains(lower, "no such host") ||
		strings.Contains(lower, "timeout") || strings.Contains(lower, "no route to host") ||
		strings.Contains(lower, "dial tcp") || strings.Contains(lower, "network is unreachable"):
		msg = "Proxmox is niet bereikbaar: controleer het adres en de poort."
	default:
		msg = "Verbindingsfout: " + raw
	}

	if conn.Secret != "" {
		msg = strings.ReplaceAll(msg, conn.Secret, "***")
	}
	return msg
}

// proposeStorage: 'local-lvm' als die bestaat en Content 'rootdir' bevat; anders de eerste opslag met rootdir;
// anders ok=false (geen geschikte opslag).
func proposeStorage(storages []adapters.Storage) (name string, ok bool) {
	hasRootdir := func(s adapters.Storage) bool {
		for _, c := range s.Content {
			if c == "rootdir" {
				return true
			}
		}
		return false
	}
	for _, s := range storages {
		if s.Name == "local-lvm" && hasRootdir(s) {
			return s.Name, true
		}
	}
	for _, s := range storages {
		if hasRootdir(s) {
			return s.Name, true
		}
	}
	return "", false
}

// proposeBridge: 'vmbr0' als die in bridges staat, anders de eerste bridge, anders "".
func proposeBridge(bridges []adapters.Bridge) string {
	for _, b := range bridges {
		if b.Name == "vmbr0" {
			return "vmbr0"
		}
	}
	if len(bridges) > 0 {
		return bridges[0].Name
	}
	return ""
}

// wizardRealArgs geeft de extra vlaggen voor dry-run en installatie bij de echte adapter:
// --address <joinAddress(Address, Port)> --token-id <TokenID> --node <Node>, plus
// --cert-fingerprint <CertFP> als die gevuld is. Nooit het geheim (dat gaat via de secret-parameter).
func wizardRealArgs(c wizardConn) []string {
	args := []string{
		"--address", joinAddress(c.Address, c.Port),
		"--token-id", c.TokenID,
		"--node", c.Node,
	}
	if c.CertFP != "" {
		args = append(args, "--cert-fingerprint", c.CertFP)
	}
	return args
}
