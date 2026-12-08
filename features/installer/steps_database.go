package installer

import (
	"context"
	"fmt"

	"fosyxinstaller/features/adapters"
)

// WithDatabaseStep vervangt de laatste stap (StepDatabase) van steps door een stap met
// dezelfde naam. Run roept eerst het databasecommando in de container aan (zoals de
// oude stap, dus scenario 'database-faalt' blijft falen met dezelfde oorzaak) en
// daarna db.Run. Undo en Check komen van db. Is de laatste stap niet StepDatabase,
// dan wordt steps ongewijzigd teruggegeven.
func WithDatabaseStep(steps []Step, pm adapters.ProxmoxClient, vmid int, db Step) []Step {
	if len(steps) == 0 || steps[len(steps)-1].Name != StepDatabase {
		return steps
	}
	out := append([]Step{}, steps[:len(steps)-1]...)
	return append(out, Step{
		Name: StepDatabase,
		Run: func(ctx context.Context) (Created, error) {
			res, err := pm.ExecInLXC(ctx, vmid, []string{adapters.DatabaseCmd})
			if err != nil {
				return Created{}, err
			}
			if res.ExitCode != 0 {
				return Created{}, fmt.Errorf("database-inrichting gaf exitcode %d", res.ExitCode)
			}
			return db.Run(ctx)
		},
		Undo:  db.Undo,
		Check: db.Check,
	})
}
