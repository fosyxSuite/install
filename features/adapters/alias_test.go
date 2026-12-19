package adapters

import (
	"context"
	"testing"
)

func TestGezondheidFaaltIsAliasOfHealthFaalt(t *testing.T) {
	sc, err := LoadScenarioRef("gezondheid-faalt")
	if err != nil || !sc.RollbackOnFailure {
		t.Fatalf("scenario: %+v, %v", sc, err)
	}
	if got := CoreScenarioFor("gezondheid-faalt"); got != CoreHealthFails {
		t.Fatalf("CoreScenarioFor = %q", got)
	}
	c, err := NewFakeCore(CoreScenarioFor("gezondheid-faalt"))
	if err != nil {
		t.Fatal(err)
	}
	if c.Health(context.Background()) == nil {
		t.Error("health moet falen")
	}
}
