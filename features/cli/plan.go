package cli

import (
	"context"
	"io"
	"os"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/plan"
	"fosyxinstaller/platform"
)

// runPlan voert `app plan` en `app plan show` (cmd.name) uit via runLogged. Bij `app plan` worden opslag en
// bridge eerst tegen de host gecontroleerd (planHostCheck); pas daarna wordt het plan opgeslagen.
func runPlan(cmd command, args []string, opts adapters.GlobalOptions, stdin io.Reader, out output) int {
	asJSON := opts.JSON
	return runLogged(cmd, out, func(out output, dbPath string) int {
		show := cmd.name == "plan show"
		if show && len(args) != 0 {
			return out.failure(exitUsage, commandHelp(cmd, out.msg))
		}

		var in planArgs
		var keuzes plan.Keuzes
		if !show {
			var err error
			if in, err = parsePlanArgs(args); err != nil {
				return out.failure(exitUsage, out.msg["planArgs"]+"\n"+commandHelp(cmd, out.msg))
			}

			var file map[string]string
			if in.Config != "" {
				data, err := os.ReadFile(in.Config)
				if err != nil {
					return out.failure(exitFailure, out.msg["planRead"])
				}
				if file, err = plan.ParseBestand(data); err != nil {
					return out.failure(adapters.ExitCode(err), err.Error())
				}
			}

			if keuzes, err = plan.KeuzesUitInvoer(plan.MergeInvoer(file, in.Values)); err != nil {
				return out.failure(adapters.ExitCode(err), err.Error())
			}
			if err = plan.CheckKeuzesZonderHost(keuzes); err != nil {
				return out.failure(adapters.ExitCode(err), err.Error())
			}
			var code int
			var ok bool
			if keuzes, code, ok = planHostCheck(keuzes, opts, stdin, dbPath, out); !ok {
				return code
			}
		}

		repo, closeDB, err := openPlanRepo(dbPath)
		if err != nil {
			return out.failure(exitFailure, out.msg["planStore"]+" "+err.Error())
		}
		defer closeDB()

		ctx := context.Background()
		if show {
			k, ok, err := repo.Load(ctx)
			if err != nil {
				return out.failure(exitFailure, out.msg["planStore"]+" "+err.Error())
			}
			if !ok {
				return out.failure(exitFailure, out.msg["planNone"])
			}
			keuzes = k
		} else if err := repo.Save(ctx, keuzes); err != nil {
			return out.failure(exitFailure, out.msg["planStore"]+" "+err.Error())
		}

		if asJSON {
			return out.json(keuzes)
		}
		return out.text(plan.FormatPlan(keuzes, map[string]string(out.msg)))
	})
}

// openPlanRepo opent en migreert de SQLite-database en geeft een plan-repository plus een sluitfunctie.
func openPlanRepo(dbPath string) (*plan.Repository, func(), error) {
	db, err := platform.OpenDB("sqlite:" + dbPath)
	if err != nil {
		return nil, nil, err
	}
	if err := platform.Migrate(db); err != nil {
		db.Close()
		return nil, nil, err
	}
	return plan.NewRepository(db, nil), func() { db.Close() }, nil
}
