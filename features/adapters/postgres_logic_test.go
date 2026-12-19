package adapters

import (
	"net/url"
	"strings"
	"testing"
)

func TestBuildPostgresDSNEscapesPasswordAndUsesPort5432(t *testing.T) {
	if PostgresPort != 5432 {
		t.Fatalf("PostgresPort = %d", PostgresPort)
	}
	raw := BuildPostgresDSN("fosyx", "p@ss:/w", "10.0.0.5")
	if strings.Contains(raw, "p@ss") {
		t.Fatalf("wachtwoord niet geëscaped: %s", raw)
	}
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	pw, _ := u.User.Password()
	if u.Scheme != "postgres" || u.User.Username() != "fosyx" || pw != "p@ss:/w" ||
		u.Hostname() != "10.0.0.5" || u.Port() != "5432" || u.Path != "/fosyx" {
		t.Fatalf("dsn klopt niet: %s", u.Redacted())
	}
}

func TestNetworkOf(t *testing.T) {
	cases := []struct {
		in, want string
		fail     bool
	}{
		{"10.0.0.5", "10.0.0.0/24", false},
		{"192.168.12.200", "192.168.12.0/24", false},
		{"fe80::1", "", true},
		{"", "", true},
		{"rommel", "", true},
		{"300.1.1.1", "", true},
	}
	for _, c := range cases {
		got, err := NetworkOf(c.in)
		if (err != nil) != c.fail || got != c.want {
			t.Errorf("NetworkOf(%q) = %q, %v", c.in, got, err)
		}
	}
}

func TestDBContainerIP(t *testing.T) {
	cases := []struct {
		in, want string
		fail     bool
	}{
		{"10.0.0.5", "10.0.0.6", false},
		{"10.0.0.0", "10.0.0.1", false},
		{"10.0.0.253", "10.0.0.254", false},
		{"", "", false},
		{"10.0.0.254", "", true},
		{"10.0.0.255", "", true},
		{"fe80::1", "", true},
		{"rommel", "", true},
	}
	for _, c := range cases {
		got, err := DBContainerIP(c.in)
		if (err != nil) != c.fail || got != c.want {
			t.Errorf("DBContainerIP(%q) = %q, %v", c.in, got, err)
		}
	}
}

func TestPostgresCommandsContent(t *testing.T) {
	all := strings.Join(PostgresCommands("Zeer-Geheim-1", "10.0.0.0/24"), "\n")
	for _, want := range []string{
		"apt.postgresql.org", "trixie-pgdg", "apt-get install -y postgresql-16",
		"fosyx", "listen_addresses='*'", "restart",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("commando's missen %q:\n%s", want, all)
		}
	}
	if !strings.Contains(strings.ToLower(all), "create database") ||
		!strings.Contains(strings.ToLower(all), "role") {
		t.Error("rol en database ontbreken")
	}
}

func TestPostgresCommandsHasExactlyOneHBARule(t *testing.T) {
	all := strings.Join(PostgresCommands("pw-123456", "10.0.0.0/24"), "\n")
	rule := "host fosyx fosyx 10.0.0.0/24 scram-sha-256"
	if strings.Count(all, rule) != 1 {
		t.Fatalf("verwacht precies één regel %q:\n%s", rule, all)
	}
	if strings.Count(all, "scram-sha-256") != 1 {
		t.Fatalf("scram-sha-256 hoort alleen in de hba-regel:\n%s", all)
	}
	for _, bad := range []string{"0.0.0.0/0", "::/0", "hostssl", "host all", "trust"} {
		if strings.Contains(all, bad) {
			t.Errorf("verboden tekst %q aanwezig:\n%s", bad, all)
		}
	}
}

func TestPostgresCommandsUseGivenNetwork(t *testing.T) {
	all := strings.Join(PostgresCommands("pw-123456", "192.168.7.0/24"), "\n")
	if !strings.Contains(all, "host fosyx fosyx 192.168.7.0/24 scram-sha-256") {
		t.Fatalf("netwerk ontbreekt:\n%s", all)
	}
	if strings.Contains(all, "10.0.0.0/24") {
		t.Fatal("ander netwerk gevonden")
	}
}
