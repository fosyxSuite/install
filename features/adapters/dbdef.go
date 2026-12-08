package adapters

import (
	"net"
	"net/url"
	"strconv"
)

// De ENIGE definitie van de Core-database. FosyxDBM-installatie (RealDBM) maakt precies
// deze gebruiker en database aan en luistert op deze poort; de DB_DSN van Core wordt
// met BuildDBDSN uit dezelfde waarden gebouwd. Nergens anders deze waarden herhalen.
const (
	DBUser = "fosyx"
	DBName = "fosyx"
	DBPort = 5433 // YSQL-poort van YugabyteDB
)

// BuildDBDSN geeft postgres://<DBUser>:<wachtwoord>@<host>:<DBPort>/<DBName>.
// host is de naam of het adres van de container.
func BuildDBDSN(host, password string) string {
	return (&url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(DBUser, password),
		Host:   net.JoinHostPort(host, strconv.Itoa(DBPort)),
		Path:   "/" + DBName,
	}).String()
}
