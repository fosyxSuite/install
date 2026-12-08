package cli

import (
	"context"
	"fmt"
	"os"
	"time"

	"fosyxinstaller/features/state"
	"fosyxinstaller/platform"
)

// runLogs toont het logboek van de laatste installatie, oudste regel eerst.
func runLogs(asJSON bool, out output) int {
	items, err := readLogItems(out)
	if err != nil {
		return out.failure(exitFailure, fmt.Sprintf(out.msg["logsFailed"], out.redact.Redact(err.Error())))
	}
	if asJSON {
		return out.json(items)
	}
	if len(items) == 0 {
		return out.text(out.msg["logsNone"] + "\n")
	}
	return out.text(formatLogItems(items))
}

// readLogItems opent de database en leest de gemaskeerde regels van de laatste installatie.
// De database is DATA_DIR/app.db als DATA_DIR gezet is (die wint van DB_DSN).
// Een database die nog niet bestaat wordt niet aangemaakt: dan is er geen logboek.
func readLogItems(out output) ([]logItem, error) {
	path, err := state.ResolveLogDBPath(os.Getenv)
	if err != nil {
		return nil, err
	}
	if _, statErr := os.Stat(path); os.IsNotExist(statErr) {
		return []logItem{}, nil
	}
	db, err := platform.OpenDB("sqlite:" + path)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	if err := platform.Migrate(db); err != nil {
		return nil, err
	}
	ctx := context.Background()
	run, found, err := state.NewRepository(db).Latest(ctx)
	if err != nil || !found {
		return []logItem{}, err
	}
	lines, err := state.NewLogRepository(db, time.Now).List(ctx, run.ID)
	if err != nil {
		return nil, err
	}
	return maskLogItems(lines, out.redact.Redact), nil
}
