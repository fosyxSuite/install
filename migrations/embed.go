package migrations

import "embed"

// FS bevat de SQL-migraties voor de lokale database.
//
//go:embed *.sql
var FS embed.FS
