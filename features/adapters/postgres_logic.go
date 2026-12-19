package adapters

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
)

// PostgresPort is de poort van de gewone PostgreSQL-server van Core (nooit 5433).
const PostgresPort = 5432

// BuildPostgresDSN geeft postgres://<user>:<wachtwoord>@<host>:5432/fosyx.
// Het wachtwoord is URL-geëscaped (url.UserPassword). DBName is de databasenaam.
func BuildPostgresDSN(user, password, host string) string {
	return (&url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(user, password),
		Host:   net.JoinHostPort(host, strconv.Itoa(PostgresPort)),
		Path:   "/" + DBName,
	}).String()
}

// NetworkOf geeft het /24-netwerk van een IPv4-adres, bv. "10.0.0.5" -> "10.0.0.0/24".
// Fout (leesbaar, Nederlands) bij ongeldige invoer, een lege waarde of een IPv6-adres.
func NetworkOf(ipv4 string) (string, error) {
	if ipv4 == "" {
		return "", errors.New("leeg IPv4-adres")
	}
	if strings.Contains(ipv4, ":") {
		return "", fmt.Errorf("%q is een IPv6-adres, alleen IPv4 is toegestaan", ipv4)
	}
	parts := strings.Split(ipv4, ".")
	if len(parts) != 4 {
		return "", fmt.Errorf("%q is geen geldig IPv4-adres", ipv4)
	}
	for _, p := range parts {
		if p == "" || len(p) > 3 {
			return "", fmt.Errorf("%q is geen geldig IPv4-adres", ipv4)
		}
		n := 0
		for _, c := range p {
			if c < '0' || c > '9' {
				return "", fmt.Errorf("%q is geen geldig IPv4-adres", ipv4)
			}
			n = n*10 + int(c-'0')
		}
		if n > 255 {
			return "", fmt.Errorf("%q is geen geldig IPv4-adres", ipv4)
		}
	}
	return parts[0] + "." + parts[1] + "." + parts[2] + ".0/24", nil
}

// DBContainerIP geeft het adres van de database-container: coreIP met het laatste
// octet +1 ("10.0.0.5" -> "10.0.0.6"). Lege invoer (DHCP) geeft "" zonder fout.
// Fout bij laatste octet 254 of 255, bij IPv6 en bij ongeldige invoer.
func DBContainerIP(coreIP string) (string, error) {
	if coreIP == "" {
		return "", nil
	}
	if strings.Contains(coreIP, ":") {
		return "", fmt.Errorf("%w: ipv6 niet ondersteund: %q", ErrUsage, coreIP)
	}
	ip := net.ParseIP(coreIP)
	if ip == nil {
		return "", fmt.Errorf("%w: ongeldig ip-adres: %q", ErrUsage, coreIP)
	}
	v4 := ip.To4()
	if v4 == nil {
		return "", fmt.Errorf("%w: geen ipv4-adres: %q", ErrUsage, coreIP)
	}
	if v4[3] == 254 || v4[3] == 255 {
		return "", fmt.Errorf("%w: geen ruimte voor database-container na %q", ErrUsage, coreIP)
	}
	return fmt.Sprintf("%d.%d.%d.%d", v4[0], v4[1], v4[2], v4[3]+1), nil
}

// PostgresCommands geeft de shellcommando's (elk een regel voor `sh -c`), in volgorde:
//  1. PGDG-repository toevoegen (apt.postgresql.org, suite trixie-pgdg, sleutel
//     ophalen) en apt-get update;
//  2. apt-get install -y postgresql-16;
//  3. rol fosyx (DBUser) met wachtwoord en database fosyx (DBName) aanmaken, idempotent
//     (bestaat de rol al: ALTER ROLE); het wachtwoord staat enkel in het SQL-commando,
//     met enkele aanhalingstekens verdubbeld, en komt nergens anders voor;
//  4. listen_addresses='*' zetten in postgresql.conf (conf.d-bestand mag);
//  5. precies ÉÉN pg_hba-regel toevoegen: "host fosyx fosyx <coreNetwork> scram-sha-256"
//     (geen andere host-regels, geen 0.0.0.0/0 of ::/0);
//  6. systemctl restart postgresql.
//
// Het wachtwoord wordt hier nooit gelogd of geprint.
func PostgresCommands(password, coreNetwork string) []string {
	// shQuote zet s tussen enkele aanhalingstekens, geschikt voor sh -c.
	shQuote := func(s string) string {
		return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
	}

	// Enkele aanhalingstekens in het wachtwoord worden in SQL verdubbeld.
	pw := strings.ReplaceAll(password, "'", "''")
	sqlScript := "DO $$ BEGIN IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'fosyx') THEN " +
		"ALTER ROLE fosyx WITH LOGIN PASSWORD '" + pw + "'; " +
		"ELSE CREATE ROLE fosyx WITH LOGIN PASSWORD '" + pw + "'; " +
		"END IF; END $$; " +
		"SELECT 'CREATE DATABASE fosyx OWNER fosyx' WHERE NOT EXISTS " +
		"(SELECT 1 FROM pg_database WHERE datname = 'fosyx') \\gexec"

	hbaRule := "host fosyx fosyx " + coreNetwork + " scram-sha-256"

	return []string{
		"apt-get install -y curl ca-certificates",
		"install -d -m 0755 /usr/share/postgresql-common/pgdg",
		"curl -fsSL -o /usr/share/postgresql-common/pgdg/apt.postgresql.org.asc https://www.postgresql.org/media/keys/ACCC4CF8.asc",
		"echo \"deb [signed-by=/usr/share/postgresql-common/pgdg/apt.postgresql.org.asc] https://apt.postgresql.org/pub/repos/apt trixie-pgdg main\" > /etc/apt/sources.list.d/pgdg.list",
		"apt-get update",
		"apt-get install -y postgresql-16",
		"printf '%s\\n' " + shQuote(sqlScript) + " | runuser -u postgres -- psql -v ON_ERROR_STOP=1 -d postgres",
		"echo \"listen_addresses='*'\" >> /etc/postgresql/16/main/postgresql.conf",
		"printf '%s\\n' " + shQuote(hbaRule) + " >> /etc/postgresql/16/main/pg_hba.conf",
		"systemctl restart postgresql",
	}
}
