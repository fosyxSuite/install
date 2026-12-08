package cli

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"fosyxinstaller/features/secrets"
	"fosyxinstaller/features/state"
	"fosyxinstaller/platform"
)

// runSecret voert 'secret set' en 'secret list' uit. Alle uitvoer (stdout,
// stderr en het logboek DATA_DIR/app.log) loopt via de gedeelde redactie.
func runSecret(cmd command, args []string, stdin io.Reader, asJSON bool, out output) int {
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
	return secretCommand(cmd, args, stdin, asJSON, dbPath, out)
}

// secretLogPath geeft DATA_DIR/app.log, of app.log naast de database.
func secretLogPath(getenv func(string) string, dbPath string) string {
	if dir := getenv("DATA_DIR"); dir != "" {
		return filepath.Join(dir, "app.log")
	}
	return filepath.Join(filepath.Dir(dbPath), "app.log")
}

// secretOutput stuurt stdout en stderr via de redactie naar de terminal én naar het logboek.
func secretOutput(out output, logFile io.Writer, name string) (output, func()) {
	logw := platform.NewRedactWriter(logFile, out.redact)
	outw := platform.NewRedactWriter(out.stdout, out.redact)
	errw := platform.NewRedactWriter(out.stderr, out.redact)
	fmt.Fprintf(logw, "%s %s\n", time.Now().UTC().Format(time.RFC3339), name)
	out.stdout = io.MultiWriter(outw, logw)
	out.stderr = io.MultiWriter(errw, logw)
	return out, func() {
		outw.Flush()
		errw.Flush()
		logw.Flush()
	}
}

// secretValueTexts geeft de waarde en elke afzonderlijke regel ervan, zodat
// ook een meerregelig geheim regel voor regel gemaskeerd wordt.
func secretValueTexts(value []byte) []string {
	texts := []string{string(value)}
	for _, line := range strings.Split(string(value), "\n") {
		if line = strings.TrimRight(line, "\r"); line != "" {
			texts = append(texts, line)
		}
	}
	return texts
}

func secretCommand(cmd command, args []string, stdin io.Reader, asJSON bool, dbPath string, out output) int {
	var in secretSetArgs
	var value []byte
	var err error
	if cmd.name == "secret set" {
		if in, err = parseSecretSetArgs(args); err != nil {
			return out.failure(exitUsage, out.msg["secretArgs"]+"\n"+commandHelp(cmd, out.msg))
		}
		if value, err = readSecretValue(in, stdin, os.Getenv); err != nil {
			return out.failure(exitFailure, out.msg["secretRead"])
		}
		out.redact.Add(secretValueTexts(value)...)
	} else if len(args) != 0 {
		return out.failure(exitUsage, out.msg["secretArgs"]+"\n"+commandHelp(cmd, out.msg))
	}

	repo, closeDB, err := openSecretRepo(dbPath)
	if err != nil {
		return out.failure(exitFailure, out.msg["secretStore"]+" "+err.Error())
	}
	defer closeDB()
	if cmd.name == "secret set" {
		return storeSecret(repo, in.Name, value, asJSON, out)
	}
	return listSecrets(repo, asJSON, out)
}

func openSecretRepo(dbPath string) (*secrets.Repository, func(), error) {
	db, err := platform.OpenDB("sqlite:" + dbPath)
	if err != nil {
		return nil, nil, fmt.Errorf("database openen is mislukt: %w", err)
	}
	return prepareSecretRepo(db)
}

func prepareSecretRepo(db *sql.DB) (*secrets.Repository, func(), error) {
	if err := platform.Migrate(db); err != nil {
		db.Close()
		return nil, nil, fmt.Errorf("database bijwerken is mislukt: %w", err)
	}
	service, err := secrets.NewService()
	if err != nil {
		db.Close()
		return nil, nil, err
	}
	return secrets.NewRepository(db, service, nil), func() { db.Close() }, nil
}

func storeSecret(repo *secrets.Repository, name string, value []byte, asJSON bool, out output) int {
	if err := repo.Set(context.Background(), name, value); err != nil {
		return out.failure(exitFailure, out.msg["secretStore"]+" "+err.Error())
	}
	if asJSON {
		return out.json(struct {
			Name  string `json:"name"`
			Saved bool   `json:"saved"`
		}{Name: name, Saved: true})
	}
	return out.text(out.msg["secretSaved"] + ": " + name + "\n")
}

func listSecrets(repo *secrets.Repository, asJSON bool, out output) int {
	items, err := repo.List(context.Background())
	if err != nil {
		return out.failure(exitFailure, out.msg["secretStore"]+" "+err.Error())
	}
	if asJSON {
		return out.json(items)
	}
	return out.text(formatSecretList(items, out.msg))
}
