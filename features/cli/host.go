package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"fosyxinstaller/features/hosts"
	"fosyxinstaller/features/license"
	"fosyxinstaller/features/secrets"
	"fosyxinstaller/features/state"
	"fosyxinstaller/platform"
)

// runLogged is het gedeelde begin van runSecret en runHost: dbPath via state.ResolveDBPath(os.Getenv),
// logboek DATA_DIR/app.log openen, geheimen redigeren en dan fn(out, dbPath) aanroepen.
func runLogged(cmd command, out output, fn func(out output, dbPath string) int) int {
	dbPath, err := state.ResolveDBPath(os.Getenv)
	if err != nil {
		return out.failure(exitFailure, err.Error())
	}
	logPath := secretLogPath(os.Getenv, dbPath)
	if err := os.MkdirAll(filepath.Dir(logPath), 0o700); err != nil {
		return out.failure(exitFailure, out.msg["secretLog"])
	}
	logFile, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return out.failure(exitFailure, out.msg["secretLog"])
	}
	defer logFile.Close()

	out.redact.Add(os.Getenv("APP_MASTER_KEY"))
	out, flush := secretOutput(out, logFile, cmd.name)
	defer flush()
	return fn(out, dbPath)
}

// runHost voert 'host add', 'host list' en 'host remove' (cmd.name) uit via runLogged en openHostRepo.
// De limiet van 'host add' komt uit de opgeslagen licentie (zie openHostRepo); fouten van 'host add'
// gaan via hostAddFailure. Het geheim komt nooit in uitvoer of logboek.
func runHost(cmd command, args []string, stdin io.Reader, asJSON bool, out output) int {
	return runLogged(cmd, out, func(out output, dbPath string) int {
		switch cmd.name {
		case "host add":
			add, err := parseHostAddArgs(args)
			if err != nil {
				return out.failure(exitUsage, out.msg["hostArgs"]+"\n"+commandHelp(cmd, out.msg))
			}
			authType := hosts.AuthToken
			path := add.TokenSecretFile
			if add.SSHKey != "" {
				authType = hosts.AuthSSH
				path = add.SSHKey
			}
			in := secretSetArgs{Source: secretFromFile, Path: path}
			if path == "-" {
				in = secretSetArgs{Source: secretFromStdin}
			}
			value, err := readSecretValue(in, stdin, os.Getenv)
			if err != nil {
				return out.failure(exitFailure, out.msg["hostRead"])
			}
			out.redact.Add(secretValueTexts(value)...)

			repo, closeDB, err := openHostRepo(dbPath)
			if err != nil {
				return out.failure(exitFailure, out.msg["hostStore"]+" "+err.Error())
			}
			defer closeDB()

			_, err = repo.Add(context.Background(), hosts.AddInput{
				Name:     add.Name,
				Address:  add.Address,
				Port:     add.Port,
				AuthType: authType,
				TokenID:  add.TokenID,
				Secret:   value,
			})
			if err != nil {
				return out.failure(exitFailure, hostAddFailure(err, add.Name, out.msg))
			}
			if asJSON {
				return out.json(map[string]any{"name": add.Name, "added": true})
			}
			return out.text(fmt.Sprintf(out.msg["hostAdded"], add.Name) + "\n")

		case "host list":
			if len(args) != 0 {
				return out.failure(exitUsage, commandHelp(cmd, out.msg))
			}
			repo, closeDB, err := openHostRepo(dbPath)
			if err != nil {
				return out.failure(exitFailure, out.msg["hostStore"]+" "+err.Error())
			}
			defer closeDB()

			items, err := repo.List(context.Background())
			if err != nil {
				return out.failure(exitFailure, hostFailure(err, "", out.msg))
			}
			if asJSON {
				return out.json(items)
			}
			return out.text(formatHostList(items, out.msg))

		case "host remove":
			if len(args) != 1 {
				return out.failure(exitUsage, commandHelp(cmd, out.msg))
			}
			name := args[0]
			repo, closeDB, err := openHostRepo(dbPath)
			if err != nil {
				return out.failure(exitFailure, out.msg["hostStore"]+" "+err.Error())
			}
			defer closeDB()

			if err := repo.Remove(context.Background(), name); err != nil {
				return out.failure(exitFailure, hostFailure(err, name, out.msg))
			}
			if asJSON {
				return out.json(map[string]any{"name": name, "removed": true})
			}
			return out.text(fmt.Sprintf(out.msg["hostRemoved"], name) + "\n")

		default:
			return out.failure(exitUsage, commandHelp(cmd, out.msg))
		}
	})
}

// openHostRepo opent en migreert de database en bouwt de hosts-opslag met versleutelde geheimen.
// De hostlimiet komt uit de opgeslagen licentie (hostLimitFromDB); zonder geldige licentie is dat 1.
func openHostRepo(dbPath string) (*hosts.Repository, func(), error) {
	db, err := platform.OpenDB("sqlite:" + dbPath)
	if err != nil {
		return nil, nil, err
	}
	if err := platform.Migrate(db); err != nil {
		db.Close()
		return nil, nil, err
	}
	service, err := secrets.NewService()
	if err != nil {
		db.Close()
		return nil, nil, err
	}
	repo := hosts.NewRepository(db, secrets.NewRepository(db, service, nil))
	repo.WithLimit(hostLimitFromDB(license.NewRepository(db)))
	return repo, func() { db.Close() }, nil
}
