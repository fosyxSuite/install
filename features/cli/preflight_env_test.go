package cli

import (
	"strings"
	"testing"

	"fosyxinstaller/features/adapters"
)

func TestApplyFakeSystemStoryVariableNames(t *testing.T) {
	env := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	sc, err := applyFakeSystem(adapters.Scenario{}, env(map[string]string{EnvFakeMemory: "2048", EnvFakeClockDiff: "120"}))
	if err != nil || sc.System == nil || sc.System.MemoryMB != 2048 || sc.System.ClockSkewSeconds != 120 {
		t.Fatalf("nieuwe namen: %+v %v", sc.System, err)
	}
	sc, _ = applyFakeSystem(adapters.Scenario{}, env(map[string]string{EnvFakeMemory: "1024", EnvFakeMemoryMB: "4096"}))
	if sc.System.MemoryMB != 1024 {
		t.Errorf("nieuwe naam moet winnen: %d", sc.System.MemoryMB)
	}
	_, err = applyFakeSystem(adapters.Scenario{}, env(map[string]string{EnvFakeClockDiff: "x"}))
	if err == nil || !strings.Contains(err.Error(), EnvFakeClockDiff) {
		t.Errorf("fout moet de variabele noemen: %v", err)
	}
}
