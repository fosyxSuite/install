package adapters

import (
	"context"
	"strings"
	"testing"
)

func TestContainerFailureScenariosAreBuiltinAndFailOnlyTheirStep(t *testing.T) {
	cases := []struct {
		name, step string
	}{
		{"create-container-faalt", StepCreate},
		{"start-container-faalt", StepStart},
	}
	for _, c := range cases {
		sc, err := LoadScenarioRef(c.name)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if !sc.RollbackOnFailure || sc.FailureFor(c.step) == nil {
			t.Errorf("%s: stap %s moet falen met terugdraaien: %+v", c.name, c.step, sc)
		}
		other := StepStart
		if c.step == StepStart {
			other = StepCreate
		}
		if sc.FailureFor(other) != nil {
			t.Errorf("%s: stap %s mag niet falen", c.name, other)
		}
	}
}

func TestCreateContainerFailureScenarioLeavesNoContainer(t *testing.T) {
	sc, _ := LoadScenarioRef("create-container-faalt")
	f := NewFakeProxmox(sc)
	err := f.CreateContainer(context.Background(), testContainerSpec())
	if err == nil || !strings.Contains(err.Error(), "aanmaken") {
		t.Fatalf("err = %v", err)
	}
	if _, found, _ := f.GetContainer(context.Background(), testContainerSpec().Name); found {
		t.Error("halve container achtergebleven")
	}
}
