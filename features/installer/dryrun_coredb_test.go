package installer

import (
	"strings"
	"testing"
)

func TestBuildDryRunStepTwoIsPostgresForCore(t *testing.T) {
	steps := BuildDryRun(dryKeuzes())
	if steps[1].Nummer != 2 || steps[1].Naam != "PostgreSQL 16 voor Core" || steps[1].Parameters["container"] != "core-db" {
		t.Errorf("stap 2: %+v", steps[1])
	}
	if steps[0].Naam != "Container aanmaken" || steps[2].Naam != "Core starten" {
		t.Errorf("volgorde: %+v", steps)
	}
	for _, s := range steps {
		all := s.Naam + " " + s.Omschrijving
		for k, v := range s.Parameters {
			all += " " + k + "=" + v
		}
		if strings.Contains(all, "5433") {
			t.Errorf("stap %d noemt poort 5433: %s", s.Nummer, all)
		}
	}
}
