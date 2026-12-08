package cli

// installConfig is het bestandsformaat en het JSON-resultaat van config show.
type installConfig struct {
	Host    string      `json:"host"`
	Storage string      `json:"storage"`
	Bridge  string      `json:"bridge"`
	IP      string      `json:"ip,omitempty"`
	DHCP    bool        `json:"dhcp"`
	Name    string      `json:"name"`
	Domain  string      `json:"domain"`
	Admin   configAdmin `json:"admin"`
	Core    *configCore `json:"core,omitempty"`
}

type configAdmin struct {
	Username    string `json:"username"`
	PasswordRef string `json:"password_ref"`
}

// configCore bevat de keuze van de Core-versie; leeg = nieuwste.
type configCore struct {
	Version string `json:"version,omitempty"`
}

// configIssue bevat een vertaalsleutel en eventueel een bekende JSON-veldnaam.
// field komt altijd uit het configuratieschema.
type configIssue struct {
	key   string
	field string
}

const configExample = `{"host":"pve.lan","storage":"local-lvm","bridge":"vmbr0","dhcp":true,"name":"fosyx","domain":"example.org","admin":{"username":"beheerder","password_ref":"env:FOSYX_ADMIN_PASSWORD"}}`
