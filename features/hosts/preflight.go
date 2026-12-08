package hosts

import (
	"context"
	"fmt"

	"fosyxinstaller/features/adapters"
)

// Preflight vraagt de metingen op en beoordeelt ze. Geeft ALTIJD zeven controles in de volgorde
// cpu, geheugen, schijf, netwerk, klok, dns, internet. Mislukt SystemInfo zelf, dan zijn alle
// zeven een fout met de oorzaak. Geen database, geen tijd.
func Preflight(ctx context.Context, pm adapters.ProxmoxClient) []PreflightCheck {
	info, err := pm.SystemInfo(ctx)
	if err != nil {
		cause := fmt.Errorf("systeemmetingen mislukt: %w", err)
		names := []string{PFCPU, PFMemory, PFDisk, PFNetwork, PFClock, PFDNS, PFInternet}
		out := make([]PreflightCheck, 0, len(names))
		for _, n := range names {
			out = append(out, PreflightCheck{Name: n, Outcome: PreflightError, Message: cause.Error()})
		}
		return out
	}
	return []PreflightCheck{
		withName(JudgeAmount(PFCPU, "kernen", MinCPUCores, info.CPUCores, info.CPUErr), PFCPU),
		withName(JudgeAmount(PFMemory, "MB", MinMemoryMB, info.MemoryMB, info.MemoryErr), PFMemory),
		withName(JudgeAmount(PFDisk, "GB", MinDiskFreeGB, info.DiskFreeGB, info.DiskErr), PFDisk),
		JudgeReach(PFNetwork, info.NetworkOK, info.NetworkErr),
		JudgeClock(info.ClockSkewSeconds, info.ClockErr),
		JudgeReach(PFDNS, info.DNSOK, info.DNSErr),
		JudgeReach(PFInternet, info.InternetOK, info.InternetErr),
	}
}

func withName(c PreflightCheck, name string) PreflightCheck {
	c.Name = name
	return c
}
