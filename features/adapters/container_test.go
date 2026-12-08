package adapters

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func testContainerSpec() ContainerSpec {
	return ContainerSpec{Name: "fosyx-core", Storage: "local-lvm", Bridge: "vmbr0", IP: "192.168.1.50/24",
		Gateway: "192.168.1.1", MemoryMB: 4096, Cores: 2, DiskGB: 32,
		Template: "local:vztmpl/debian-12-standard_12.7-1_amd64.tar.zst"}
}

func TestContainerCreateAndGetReturnSameSettings(t *testing.T) {
	ctx := context.Background()
	var pm ProxmoxClient = NewFakeProxmox(Scenario{})
	spec := testContainerSpec()
	if err := pm.CreateContainer(ctx, spec); err != nil {
		t.Fatal(err)
	}
	got, ok, err := pm.GetContainer(ctx, "fosyx-core")
	if err != nil || !ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
	if !reflect.DeepEqual(got.Spec, spec) {
		t.Fatalf("spec %+v", got.Spec)
	}
	if got.Status != ContainerStopped {
		t.Fatalf("status %q", got.Status)
	}
}

func TestContainerStartReportsRunning(t *testing.T) {
	ctx := context.Background()
	pm := NewFakeProxmox(Scenario{})
	_ = pm.CreateContainer(ctx, testContainerSpec())
	if err := pm.StartContainer(ctx, "fosyx-core"); err != nil {
		t.Fatal(err)
	}
	got, _, _ := pm.GetContainer(ctx, "fosyx-core")
	if got.Status != "running" {
		t.Fatalf("status %q", got.Status)
	}
}

func TestContainerUnknownNameIsNotFoundWithoutError(t *testing.T) {
	_, ok, err := NewFakeProxmox(Scenario{}).GetContainer(context.Background(), "bestaat-niet")
	if ok || err != nil {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
}

func TestContainerStartUnknownAndDuplicateCreate(t *testing.T) {
	ctx := context.Background()
	pm := NewFakeProxmox(Scenario{})
	if err := pm.StartContainer(ctx, "x"); !errors.Is(err, ErrContainerNotFound) {
		t.Fatalf("err %v", err)
	}
	_ = pm.CreateContainer(ctx, testContainerSpec())
	if err := pm.CreateContainer(ctx, testContainerSpec()); err == nil {
		t.Fatal("dubbel aanmaken moet falen")
	}
}

func TestContainerCreateFailureScenarioHasReadableCause(t *testing.T) {
	pm := NewFakeProxmox(InsufficientStorageScenario())
	err := pm.CreateContainer(context.Background(), testContainerSpec())
	if err == nil || !strings.Contains(err.Error(), "onvoldoende opslagruimte") {
		t.Fatalf("err %v", err)
	}
	if _, ok, _ := pm.GetContainer(context.Background(), "fosyx-core"); ok {
		t.Fatal("mislukte create mag niets achterlaten")
	}
}
