package cli

import (
	"bufio"
	"io"
)

// wizardAnswers zijn de antwoorden van de wizard (geen geheimen behalve AdminPassword, dat nooit wordt bewaard).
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
	CoreVersion   string      // leeg = nieuwste
	Conn          *wizardConn // alleen bij de echte adapter
}

// wizardIO bundelt de gedeelde invoerlezer en de uitvoer van één wizardsessie.
type wizardIO struct {
	in  *bufio.Reader
	out output
	// raw is de oorspronkelijke stdin (nodig om echo uit te zetten bij geheimen).
	raw io.Reader
	// temp onthoudt het zelf gemaakte tijdelijke API-token (nil in tests zonder login).
	temp *wizardTemp
}

const (
	wizardDefaultName   = "fosyx-core"
	wizardDefaultDomain = "fosyx.example"
	wizardDefaultAdmin  = "beheerder"
	wizardPasswordEnv   = "FOSYX_ADMIN_PASSWORD"
)
