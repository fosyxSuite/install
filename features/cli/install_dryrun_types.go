package cli

// dryRunConfig zijn de keuzes voor `app install --dry-run` (plat bestandsformaat, zie decodeDryRunConfig).
type dryRunConfig struct {
	Host      string
	Storage   string
	Bridge    string
	DHCP      bool
	IP        string
	Gateway   string
	Name      string
	Domain    string
	AdminUser string
}

// dryRunStapItem is één stap in de uitvoer van `app install --dry-run --json`.
type dryRunStapItem struct {
	Nummer       int               `json:"nummer"`
	Naam         string            `json:"naam"`
	Omschrijving string            `json:"omschrijving"`
	Parameters   map[string]string `json:"parameters"`
}

// dryRunReport is het JSON-document van `app install --dry-run --json`: beide lijsten zijn nooit null.
type dryRunReport struct {
	Preflight []preflightItem  `json:"preflight"`
	Stappen   []dryRunStapItem `json:"stappen"`
}
