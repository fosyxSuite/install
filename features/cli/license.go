package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"fosyxinstaller/features/license"
	"fosyxinstaller/features/state"
	"fosyxinstaller/platform"
)

// runLicense voert 'license set' en 'license show' (cmd.name) uit. dbPath via
// state.ResolveDBPath(os.Getenv) (fout: out.failure(exitFailure, err.Error())); database openen met
// platform.OpenDB("sqlite:"+dbPath) + platform.Migrate (fout: out.failure(exitFailure, msg["licenseStore"]+" "+err.Error())),
// license.NewRepository(db), db altijd sluiten.
//   - license set: precies één argument (anders out.failure(exitUsage, msg["licenseArgs"]+"\n"+commandHelp(cmd, msg)));
//     "-" = lees stdin, anders het bestand (leesfout: out.failure(exitFailure, msg["licenseRead"])).
//     pub via license.ParsePublicKey(os.Getenv("APP_LICENSE_PUBKEY")), dan license.Verify(key, pub, time.Now()).
//     Fout van een van beide: out.failure(exitFailure, fmt.Sprintf(msg["licenseInvalid"], licenseReason(err, msg))); NIETS opslaan.
//     Succes: repo.Save (fout: msg["licenseStore"]+" "+err.Error()), dan formatLicense via out.text, exitcode 0;
//     met --json (de asJSON parameter): out.json(licentie) i.p.v. tekst.
//   - license show: argumenten alleen eventueel "--json" (anders exitUsage). license.Active met APP_LICENSE_PUBKEY:
//     geldig -> formatLicense (json: de License); anders msg["licenseNone"] (json: {"edition":"community","max_nodes":1}),
//     exitcode 0.
//
// De sleutel zelf komt niet in de uitvoer.
func runLicense(cmd command, args []string, stdin io.Reader, asJSON bool, out output) int {
	dbPath, err := state.ResolveDBPath(os.Getenv)
	if err != nil {
		return out.failure(exitFailure, err.Error())
	}
	db, err := platform.OpenDB("sqlite:" + dbPath)
	if err != nil {
		return out.failure(exitFailure, out.msg["licenseStore"]+" "+err.Error())
	}
	defer db.Close()
	if err := platform.Migrate(db); err != nil {
		return out.failure(exitFailure, out.msg["licenseStore"]+" "+err.Error())
	}
	repo := license.NewRepository(db)
	ctx := context.Background()
	pubHex := os.Getenv("APP_LICENSE_PUBKEY")

	switch cmd.name {
	case "license set":
		if len(args) != 1 {
			return out.failure(exitUsage, out.msg["licenseArgs"]+"\n"+commandHelp(cmd, out.msg))
		}
		var data []byte
		var readErr error
		if args[0] == "-" {
			data, readErr = io.ReadAll(stdin)
		} else {
			data, readErr = os.ReadFile(args[0])
		}
		if readErr != nil {
			return out.failure(exitFailure, out.msg["licenseRead"])
		}
		key := strings.TrimSpace(string(data))

		pub, err := license.ParsePublicKey(pubHex)
		if err != nil {
			return out.failure(exitFailure, fmt.Sprintf(out.msg["licenseInvalid"], licenseReason(err, out.msg)))
		}
		lic, err := license.Verify(key, pub, time.Now())
		if err != nil {
			return out.failure(exitFailure, fmt.Sprintf(out.msg["licenseInvalid"], licenseReason(err, out.msg)))
		}
		if err := repo.Save(ctx, key); err != nil {
			return out.failure(exitFailure, out.msg["licenseStore"]+" "+err.Error())
		}
		if asJSON {
			return out.json(lic)
		}
		return out.text(formatLicense(lic, out.msg))

	case "license show":
		if len(args) > 1 || (len(args) == 1 && args[0] != "--json") {
			return out.failure(exitUsage, commandHelp(cmd, out.msg))
		}
		asJSON = asJSON || len(args) == 1
		lic, err := license.Active(ctx, repo, pubHex, time.Now())
		if err != nil {
			if asJSON {
				return out.json(map[string]any{"edition": "community", "max_nodes": 1})
			}
			return out.text(out.msg["licenseNone"])
		}
		if asJSON {
			return out.json(lic)
		}
		return out.text(formatLicense(lic, out.msg))
	}

	return out.failure(exitUsage, commandHelp(cmd, out.msg))
}

var (
	_ = os.Getenv
	_ = state.ResolveDBPath
	_ = platform.OpenDB
	_ = license.Verify
)
