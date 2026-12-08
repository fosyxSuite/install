package cli

import (
	"context"
	"time"

	"fosyxinstaller/features/installer"
	"fosyxinstaller/features/state"
)

// logSink geeft een LogFunc die regels in het logboek van deze installatie bewaart.
// Stap en bericht gaan eerst door de redactor van de run; fouten bij bewaren worden
// genegeerd (het logboek mag een installatie nooit laten mislukken).
func (r *installRun) logSink(ctx context.Context) installer.LogFunc {
	repo := state.NewLogRepository(r.st.db, time.Now)
	return func(step, level, msg string) {
		_ = repo.Append(context.WithoutCancel(ctx), state.LogLine{
			InstallID: r.prev.ID, Step: r.out.redact.Redact(step), Level: level,
			Message: r.out.redact.Redact(msg),
		}, nil)
	}
}
