package adapters

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestStopContainerStopsAndIsRecorded(t *testing.T) {
	ctx := context.Background()
	pm := NewFakeProxmox(Scenario{})
	_ = pm.CreateContainer(ctx, ContainerSpec{Name: "core"})
	_ = pm.StartContainer(ctx, "core")
	if err := pm.StopContainer(ctx, "core"); err != nil {
		t.Fatal(err)
	}
	info, ok, _ := pm.GetContainer(ctx, "core")
	if !ok || info.Status != ContainerStopped {
		t.Fatalf("container = %+v %v", info, ok)
	}
	want := []string{"create-container core", "start-container core", "stop-container core"}
	if !reflect.DeepEqual(pm.Calls(), want) {
		t.Errorf("calls %v", pm.Calls())
	}
	if err := pm.StopContainer(ctx, "nope"); !errors.Is(err, ErrContainerNotFound) {
		t.Errorf("onbekend: %v", err)
	}
}

func TestStopContainerFailureScenarioFailsReadably(t *testing.T) {
	ctx := context.Background()
	pm := NewFakeProxmox(Scenario{Fail: map[string]string{StepStop: "stoppen geweigerd"}})
	_ = pm.CreateContainer(ctx, ContainerSpec{Name: "core"})
	err := pm.StopContainer(ctx, "core")
	if err == nil || !strings.Contains(err.Error(), "stoppen geweigerd") {
		t.Fatalf("err = %v", err)
	}
}

func TestPersistentStopContainerIsSaved(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), FakeHostFile)
	p := NewPersistentFake(Scenario{}, path)
	_ = p.CreateContainer(ctx, ContainerSpec{Name: "core"})
	_ = p.StartContainer(ctx, "core")
	if err := p.StopContainer(ctx, "core"); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if !strings.Contains(string(data), `"stopped"`) || strings.Contains(string(data), `"running"`) {
		t.Errorf("bestand = %s", data)
	}
}
