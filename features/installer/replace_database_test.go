package installer

import (
	"context"
	"testing"
)

func TestReplaceDatabaseStepReplacesInPlaceWithDatabaseName(t *testing.T) {
	marker := func(context.Context) (Created, error) { return Created{VMID: 7}, nil }
	steps := []Step{{Name: StepCreateContainer}, {Name: StepDatabase}, {Name: "core"}}
	out := ReplaceDatabaseStep(steps, Step{Name: StepCoreDB, Run: marker})
	if len(out) != 3 || out[0].Name != StepCreateContainer || out[1].Name != StepDatabase || out[2].Name != "core" {
		t.Fatalf("stappen: %+v", out)
	}
	if c, _ := out[1].Run(context.Background()); c.VMID != 7 {
		t.Errorf("de nieuwe stap draait niet: %+v", c)
	}
	if steps[1].Run != nil {
		t.Errorf("invoer is gewijzigd")
	}
}

func TestReplaceDatabaseStepWithoutDatabaseStepChangesNothing(t *testing.T) {
	steps := []Step{{Name: StepCreateContainer}, {Name: "core"}}
	out := ReplaceDatabaseStep(steps, Step{Name: StepCoreDB})
	if len(out) != 2 || out[0].Name != StepCreateContainer || out[1].Name != "core" {
		t.Errorf("stappen: %+v", out)
	}
}
