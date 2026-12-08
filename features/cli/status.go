package cli

import (
	"context"
	"fmt"
	"os"

	"fosyxinstaller/features/state"
	"fosyxinstaller/platform"
)

// runStatus toont het aantal installaties en, als de laatste installatie stappen
// heeft, per stap de status in leesbare tekst. Met --json: {"installaties":[{"id","stappen":[...]}]}.
// De database staat in DATA_DIR (zie state.ResolveDBPath).
func runStatus(asJSON bool, out output) int {
	path, err := state.ResolveDBPath(os.Getenv)
	if err != nil {
		return out.failure(exitFailure, err.Error())
	}
	db, err := platform.OpenDB("sqlite:" + path)
	if err != nil {
		return out.failure(exitFailure, fmt.Sprintf("Database openen is mislukt. Controleer het pad en de toegangsrechten: %v", err))
	}
	defer db.Close()

	if err := platform.Migrate(db); err != nil {
		return out.failure(exitFailure, fmt.Sprintf("Database bijwerken is mislukt. Controleer de schrijfrechten en schijfruimte: %v", err))
	}
	repo := state.NewRepository(db)
	if asJSON {
		runs, err := repo.All(context.Background())
		if err != nil {
			return out.failure(exitFailure, fmt.Sprintf("Installaties lezen is mislukt. Controleer het SQLite-bestand: %v", err))
		}
		return out.text(state.StatusJSONRuns(runs) + "\n")
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM installaties").Scan(&count); err != nil {
		return out.failure(exitFailure, fmt.Sprintf("Installaties tellen is mislukt. Controleer het SQLite-bestand: %v", err))
	}
	run, found, err := repo.Latest(context.Background())
	if err != nil {
		return out.failure(exitFailure, fmt.Sprintf("Stappen lezen is mislukt. Controleer het SQLite-bestand: %v", err))
	}
	var steps []state.StepRow
	if found {
		steps = run.Steps
	}
	return out.text(state.FormatStatusSteps(count, steps) + "\n")
}
