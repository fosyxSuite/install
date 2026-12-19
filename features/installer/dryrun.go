package installer

// BuildDryRun bouwt de lijst van altijd vijf stappen, zonder I/O en zonder iets te wijzigen.
// Volgorde en nummers: 1 "Container aanmaken" (parameters host, opslag, bridge, ip, naam, domein;
// ip is het IP uit de keuzes, of "dhcp" als DHCP aan staat; gateway alleen als gevuld),
// 2 "PostgreSQL 16 voor Core" (parameter container="core-db", en wachtwoord="***" als Wachtwoord gevuld is),
// 3 "Core starten" (parameter token="***" en sleutel="***" alleen als die gevuld zijn),
// 4 "Eerste beheerder aanmaken" (parameter gebruikersnaam=Beheerder, wachtwoord="***" als gevuld; nooit de waarde),
// 5 "Gezondheidscontrole". Elke stap heeft een Nederlandse Omschrijving (één zin) en een niet-nil Parameters-map.
// Geheime waarden komen nergens in Omschrijving of Parameters, alleen "***".
func BuildDryRun(k DryRunKeuzes) []DryRunStap {
	ip := k.IP
	if k.DHCP {
		ip = "dhcp"
	}

	p1 := map[string]string{
		"host":   k.Host,
		"opslag": k.Opslag,
		"bridge": k.Bridge,
		"ip":     ip,
		"naam":   k.Naam,
		"domein": k.Domein,
	}
	if k.Gateway != "" {
		p1["gateway"] = k.Gateway
	}

	p2 := map[string]string{"container": "core-db"}
	if k.Wachtwoord != "" {
		p2["wachtwoord"] = "***"
	}

	p3 := map[string]string{}
	if k.Token != "" {
		p3["token"] = "***"
	}
	if k.Sleutel != "" {
		p3["sleutel"] = "***"
	}

	p4 := map[string]string{
		"gebruikersnaam": k.Beheerder,
	}
	if k.Wachtwoord != "" {
		p4["wachtwoord"] = "***"
	}

	p5 := map[string]string{}

	return []DryRunStap{
		{
			Nummer:       1,
			Naam:         "Container aanmaken",
			Omschrijving: "Maakt de LXC-container aan met het opgegeven netwerk en de opgegeven opslag.",
			Parameters:   p1,
		},
		{
			Nummer:       2,
			Naam:         "PostgreSQL 16 voor Core",
			Omschrijving: "Maakt de container core-db aan en installeert daarin PostgreSQL 16 voor Core.",
			Parameters:   p2,
		},
		{
			Nummer:       3,
			Naam:         "Core starten",
			Omschrijving: "Start de FosyxCore-dienst met de opgegeven registratiegegevens.",
			Parameters:   p3,
		},
		{
			Nummer:       4,
			Naam:         "Eerste beheerder aanmaken",
			Omschrijving: "Maakt het eerste beheerdersaccount aan met de opgegeven gebruikersnaam.",
			Parameters:   p4,
		},
		{
			Nummer:       5,
			Naam:         "Gezondheidscontrole",
			Omschrijving: "Controleert of alle onderdelen van de installatie correct werken.",
			Parameters:   p5,
		},
	}
}
