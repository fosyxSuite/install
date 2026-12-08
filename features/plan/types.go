package plan

// Keuzes zijn de keuzes van de gebruiker voor de installatie.
type Keuzes struct {
	Host    string `json:"host"`
	Opslag  string `json:"opslag"`
	Bridge  string `json:"bridge"`
	DHCP    bool   `json:"dhcp"`
	IP      string `json:"ip"`      // CIDR, bv. 192.168.1.50/24
	Gateway string `json:"gateway"` // bv. 192.168.1.1
	Naam    string `json:"naam"`
	Domein  string `json:"domein"`
}
