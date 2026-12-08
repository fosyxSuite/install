package hosts

import (
	"context"

	"fosyxinstaller/features/adapters"
)

// CheckHost vraagt versie, rechten, opslag en bridges op bij de adapter en beoordeelt ze.
// De volgorde is versie, rechten, opslag, netwerk. Een opvraging die faalt geeft een
// mislukte controle (FailedCheck) en stopt de rest niet. Leest geen database.
func CheckHost(ctx context.Context, pm adapters.ProxmoxClient) HostReport {
	var checks []Check

	if v, err := pm.Version(ctx); err != nil {
		checks = append(checks, FailedCheck(CheckVersion, err))
	} else {
		checks = append(checks, JudgeVersion(v))
	}
	if p, err := pm.Permissions(ctx); err != nil {
		checks = append(checks, FailedCheck(CheckPrivileges, err))
	} else {
		checks = append(checks, JudgePrivileges(p))
	}
	if s, err := pm.Storages(ctx); err != nil {
		checks = append(checks, FailedCheck(CheckStorage, err))
	} else {
		checks = append(checks, JudgeStorage(s))
	}
	if b, err := pm.Bridges(ctx); err != nil {
		checks = append(checks, FailedCheck(CheckNetwork, err))
	} else {
		checks = append(checks, JudgeBridges(b))
	}
	return HostReport{Checks: checks, Outcome: Summarize(checks)}
}
