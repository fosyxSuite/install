package installer

// DryRunKeuzes zijn de installatiekeuzes waaruit de dry-run wordt opgebouwd.
// Wachtwoord, Token en Sleutel zijn geheimen: ze mogen nooit in de uitvoer komen.
type DryRunKeuzes struct {
	Host       string
	Opslag     string
	Bridge     string
	DHCP       bool
	IP         string // CIDR, leeg bij DHCP
	Gateway    string
	Naam       string
	Domein     string
	Beheerder  string // gebruikersnaam van de eerste beheerder
	Wachtwoord string // geheim
	Token      string // geheim
	Sleutel    string // geheim
}

// DryRunStap is één stap in het overzicht van wat de installatie gaat doen.
type DryRunStap struct {
	Nummer       int
	Naam         string
	Omschrijving string
	Parameters   map[string]string
}
