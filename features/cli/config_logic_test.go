package cli

import (
	"strings"
	"testing"
)

const validInstallJSON = `{
	"host": "pve.lan",
	"storage": "local-lvm",
	"bridge": "vmbr0",
	"dhcp": true,
	"name": "fosyx",
	"domain": "b.nl",
	"admin": {"username": "beheerder", "password_ref": "env:FOSYX_ADMIN_PASSWORD"}
}`

func validInstallConfig() installConfig {
	return installConfig{
		Host: "pve.lan", Storage: "local-lvm", Bridge: "vmbr0", DHCP: true,
		Name: "fosyx", Domain: "b.nl",
		Admin: configAdmin{Username: "beheerder", PasswordRef: "env:FOSYX_ADMIN_PASSWORD"},
	}
}

func TestDecodeInstallConfig(t *testing.T) {
	got, issue := decodeInstallConfig([]byte(validInstallJSON))
	assertConfigIssue(t, issue, "", "")
	if want := validInstallConfig(); got != want {
		t.Errorf("configuratie = %+v, verwacht %+v", got, want)
	}

	for _, tc := range []struct {
		name, input, key, field string
	}{
		{name: "leeg", input: "", key: "configJSON"},
		{name: "lijst", input: "[]", key: "configJSON"},
		{name: "null", input: "null", key: "configJSON"},
		{name: "extra object", input: "{} {}", key: "configJSON"},
		{name: "ongeldige komma", input: `{"host":"pve.lan",}`, key: "configJSON"},
		{name: "dubbel veld", input: `{"host":"pve1","host":"pve2"}`, key: "configField"},
		{name: "onbekend veld", input: `{"storge":"local"}`, key: "configField"},
		{name: "wachtwoord bovenaan", input: `{"password":""}`, key: "configPassword"},
		{name: "wachtwoord beheerder", input: `{"admin":{"PassWord":null}}`, key: "configPassword"},
		{name: "wachtwoord met JSON-escape", input: `{"admin":{"pass\u0077ord":"waarde"}}`, key: "configPassword"},
		{name: "wachtwoord vóór herhaald object", input: `{"admin":{"password":"waarde"},"admin":{}}`, key: "configField"},
		{name: "beheerder als tekst", input: `{"admin":"beheerder"}`, key: "configValue", field: "admin"},
		{name: "beheerder als null", input: `{"admin":null}`, key: "configValue", field: "admin"},
		{name: "naam als getal", input: `{"admin":{"username":1}}`, key: "configValue", field: "admin.username"},
		{name: "DHCP als tekst", input: `{"dhcp":"true"}`, key: "configValue", field: "dhcp"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, issue := decodeInstallConfig([]byte(tc.input))
			assertConfigIssue(t, issue, tc.key, tc.field)
		})
	}
}

func TestMergeInstallConfig(t *testing.T) {
	file := validInstallConfig()
	flags := installConfig{
		Host: "pve2.lan", Storage: "data", Bridge: "vmbr1", IP: "192.0.2.9/24",
		Name: "core", Domain: "a.nl", Admin: configAdmin{Username: "ops", PasswordRef: "secret:core"},
	}
	static := file
	static.DHCP, static.IP = false, "192.0.2.9/24"
	both := static
	both.DHCP = true
	noIP := static
	noIP.IP = ""
	withoutNetwork := file
	withoutNetwork.DHCP = false
	emptyDomain := file
	emptyDomain.Domain = ""
	adminOnly := file
	adminOnly.Admin.Username = flags.Admin.Username

	for _, tc := range []struct {
		name       string
		file, args installConfig
		explicit   map[string]bool
		want       installConfig
	}{
		{"afwezige vlaggen", file, flags, nil, file},
		{"alle vlaggen", file, flags, map[string]bool{
			"host": true, "storage": true, "bridge": true, "ip": true, "dhcp": true,
			"name": true, "domain": true, "admin": true, "admin-password-ref": true,
		}, flags},
		{"lege vlag overschrijft", file, installConfig{}, map[string]bool{"domain": true}, emptyDomain},
		{"geneste velden afzonderlijk", file, flags, map[string]bool{"admin": true}, adminOnly},
		{"statisch vervangt DHCP", file, flags, map[string]bool{"ip": true}, static},
		{"DHCP vervangt statisch", static, file, map[string]bool{"dhcp": true}, file},
		{"expliciet leeg IP", static, installConfig{}, map[string]bool{"ip": true}, noIP},
		{"expliciet DHCP uit", file, installConfig{}, map[string]bool{"dhcp": true}, withoutNetwork},
		{"twee expliciete modi", static, both, map[string]bool{"ip": true, "dhcp": true}, both},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := mergeInstallConfig(tc.file, tc.args, tc.explicit); got != tc.want {
				t.Errorf("configuratie = %+v, verwacht %+v", got, tc.want)
			}
		})
	}
}

func TestValidateInstallConfig(t *testing.T) {
	assertConfigIssue(t, validateInstallConfig(validInstallConfig()), "", "")

	for _, tc := range []struct {
		field string
		clear func(*installConfig)
	}{
		{"host", func(c *installConfig) { c.Host = " " }},
		{"storage", func(c *installConfig) { c.Storage = "" }},
		{"bridge", func(c *installConfig) { c.Bridge = "" }},
		{"name", func(c *installConfig) { c.Name = "" }},
		{"domain", func(c *installConfig) { c.Domain = "" }},
		{"admin.username", func(c *installConfig) { c.Admin.Username = "" }},
		{"admin.password_ref", func(c *installConfig) { c.Admin.PasswordRef = "" }},
	} {
		t.Run(tc.field, func(t *testing.T) {
			cfg := validInstallConfig()
			tc.clear(&cfg)
			assertConfigIssue(t, validateInstallConfig(cfg), "configMissing", tc.field)
		})
	}
}

func TestValidateConfigNetwork(t *testing.T) {
	for _, tc := range []struct {
		name, ip   string
		dhcp       bool
		key, field string
	}{
		{"DHCP", "", true, "", ""},
		{"IPv4", "192.0.2.9", false, "", ""},
		{"IPv4 met prefix", "192.0.2.9/24", false, "", ""},
		{"IPv6 met prefix", "2001:db8::9/64", false, "", ""},
		{"botsende modi", "192.0.2.9", true, "configNetwork", ""},
		{"geen modus", " ", false, "configMissing", "ip"},
		{"ongeldig IP", "pve.lan", false, "configValue", "ip"},
		{"ongeldige prefix", "192.0.2.9/33", false, "configValue", "ip"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assertConfigIssue(t, validateConfigNetwork(tc.ip, tc.dhcp), tc.key, tc.field)
		})
	}
}

func TestValidatePasswordRef(t *testing.T) {
	for _, tc := range []struct{ ref, key string }{
		{"secret:core-admin", ""},
		{"file:config/admin.txt", ""},
		{`file:C:\config\admin.txt`, ""},
		{"env:FOSYX_ADMIN_PASSWORD", ""},
		{"wachtwoord", "configRef"},
		{"secret:", "configRef"},
		{"file: ", "configRef"},
		{"env:9ONGELDIG", "configRef"},
		{"env:MET-STREEP", "configRef"},
	} {
		t.Run(tc.ref, func(t *testing.T) {
			assertConfigIssue(t, validatePasswordRef(tc.ref), tc.key, "")
		})
	}
}

func TestFormatInstallConfigKeepsValuesOnOneLine(t *testing.T) {
	cfg := validInstallConfig()
	cfg.Name = "core\nandere rij"
	got := formatInstallConfig(cfg, dutch())
	if !strings.HasPrefix(got, "Installatieconfiguratie\n") ||
		!strings.Contains(got, `"core\nandere rij"`) ||
		strings.Contains(got, "\nandere rij") || strings.Contains(got, "\nip ") ||
		!strings.HasSuffix(got, "\n") {
		t.Fatalf("onverwachte weergave: %q", got)
	}
}

func assertConfigIssue(t *testing.T, got *configIssue, key, field string) {
	t.Helper()
	if key == "" {
		if got != nil {
			t.Fatalf("onverwachte configuratiefout: %+v", got)
		}
		return
	}
	if got == nil || got.key != key || got.field != field {
		t.Fatalf("configuratiefout = %+v, verwacht %q voor %q", got, key, field)
	}
}
