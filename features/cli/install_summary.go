package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/netip"
	"strings"
	"time"
)

// summaryAdminUser is de standaardgebruiker van Core (wachtwoord: ook "admin", tot de eerste login).
const summaryAdminUser = "admin"

// installSummary is het slotoverzicht na een geslaagde installatie.
type installSummary struct {
	URL       string
	NextSteps []string
}

// summaryURL maakt "https://<ip>/" van een IPv4-adres. Geen geldig IPv4 (IPv6, hostnaam,
// prefix, leeg): ok is false.
func summaryURL(ip string) (string, bool) {
	a, err := netip.ParseAddr(strings.TrimSpace(ip))
	if err != nil || !a.Is4() {
		return "", false
	}
	return "https://" + a.String() + "/", true
}

// summaryNextSteps geeft precies vijf stappen, zonder nummering.
func summaryNextSteps(english bool) []string {
	if english {
		return []string{
			"Log in at the URL with user admin and password admin.",
			"Change the password (Core asks for it at the first login).",
			"Under Database, create a PostgreSQL instance.",
			"Under Storage, create a Ceph instance.",
			"Install your first application.",
		}
	}
	return []string{
		"Inloggen op de URL met gebruiker admin en wachtwoord admin.",
		"Het wachtwoord wijzigen (Core vraagt hierom bij de eerste login).",
		"Onder Database een PostgreSQL-instantie aanmaken.",
		"Onder Storage een Ceph-instantie aanmaken.",
		"De eerste applicatie installeren.",
	}
}

// formatSummary geeft de tekst: URL-regel, inloggegevens, wijzigingsmelding, genummerde stappen.
func formatSummary(s installSummary, english bool) string {
	var b strings.Builder
	if english {
		fmt.Fprintf(&b, "\nURL: %s\nuser: admin, password: admin\nchange this password at the first login\nNext steps:\n", s.URL)
	} else {
		fmt.Fprintf(&b, "\nURL: %s\ngebruiker: admin, wachtwoord: admin\nwijzig dit wachtwoord bij de eerste login\nVolgende stappen:\n", s.URL)
	}
	for i, step := range s.NextSteps {
		fmt.Fprintf(&b, "%d. %s\n", i+1, step)
	}
	return b.String()
}

// mergeSummaryJSON voegt url, admin_user, must_change_password en next_steps toe aan één JSON-object.
func mergeSummaryJSON(raw []byte, s installSummary) ([]byte, error) {
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	for key, val := range map[string]any{
		"url": s.URL, "admin_user": summaryAdminUser, "must_change_password": true, "next_steps": s.NextSteps,
	} {
		enc, err := json.Marshal(val)
		if err != nil {
			return nil, err
		}
		doc[key] = enc
	}
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(doc); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// coreSummary bepaalt het overzicht uit het IPv4-adres van de Core-container.
// ok is false als het adres onbekend is of geen IPv4 is: dan komt er geen overzicht.
func coreSummary(note *adminPasswordNote, english bool) (installSummary, bool) {
	if note == nil || note.CoreIPv4 == nil {
		return installSummary{}, false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	ip, err := note.CoreIPv4(ctx)
	if err != nil {
		return installSummary{}, false
	}
	url, ok := summaryURL(ip)
	if !ok {
		return installSummary{}, false
	}
	return installSummary{URL: url, NextSteps: summaryNextSteps(english)}, true
}

// finishInstallJSON schrijft de opgevangen JSON naar w. Alleen bij exitcode 0 en een bekend
// IPv4-adres komen de overzichtsvelden erbij; anders gaat de uitvoer ongewijzigd door.
func finishInstallJSON(code int, raw []byte, w io.Writer, note *adminPasswordNote, english bool) int {
	if code == exitOK {
		if s, ok := coreSummary(note, english); ok {
			if merged, err := mergeSummaryJSON(raw, s); err == nil {
				raw = merged
			}
		}
	}
	if _, err := w.Write(raw); err != nil {
		return exitFailure
	}
	return code
}
