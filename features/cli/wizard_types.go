package cli

import (
	"bufio"
	"io"
)

// wizardAnswers zijn de keuzes die de wizard verzamelt (stappen 1 t/m 3).
// AdminPassword wordt alleen in het geheugen gehouden en nooit naar een bestand geschreven.
type wizardAnswers struct {
	Host          string
	Storage       string
	Bridge        string
	DHCP          bool
	IP            string
	Name          string
	Domain        string
	AdminUser     string
	AdminPassword string
	CoreVersion   string // leeg = nieuwste
}

// wizardIO bundelt de gedeelde invoerlezer en de uitvoer van één wizardsessie.
type wizardIO struct {
	in  *bufio.Reader
	out output
	// raw is de oorspronkelijke stdin (nodig om echo uit te zetten bij geheimen).
	raw io.Reader
}

const (
	wizardDefaultName   = "fosyx-core"
	wizardDefaultDomain = "fosyx.example"
	wizardDefaultAdmin  = "beheerder"
	wizardPasswordEnv   = "FOSYX_ADMIN_PASSWORD"
)
