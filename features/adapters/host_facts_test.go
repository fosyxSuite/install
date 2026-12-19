package adapters

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

const factsFile = `{"node":"pve1","storages":[{"name":"local","type":"dir","content":["rootdir","vztmpl"],"free_bytes":10737418240,"active":true}],"bridges":[{"name":"vmbr0"}],"templates":["other:vztmpl/x.tar.zst"],"100":"running","101":"stopped"}`

func factsFake(t *testing.T) (*PersistentFake, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), FakeHostFile)
	if err := os.WriteFile(path, []byte(factsFile), 0o600); err != nil {
		t.Fatal(err)
	}
	return NewPersistentFake(Scenario{}, path), path
}

func TestHostFactsComeFromFakeHostFile(t *testing.T) {
	p, _ := factsFake(t)
	f, err := p.HostFacts(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if f.Node != "pve1" || len(f.Storages) != 1 || f.Storages[0].Name != "local" || len(f.Bridges) != 1 {
		t.Fatalf("facts: %+v", f)
	}
	if len(f.UsedVMIDs) != 2 || f.UsedVMIDs[0] != 100 || f.UsedVMIDs[1] != 101 || len(f.Templates) != 1 {
		t.Fatalf("ids/templates: %+v", f)
	}
}

func TestHostFactsDefaultsWithoutFile(t *testing.T) {
	p := NewPersistentFake(Scenario{}, filepath.Join(t.TempDir(), FakeHostFile))
	f, err := p.HostFacts(context.Background())
	if err != nil || f.Node != "pve" || len(f.Storages) == 0 || len(f.Bridges) == 0 || len(f.Templates) != 0 {
		t.Fatalf("facts %+v, err %v", f, err)
	}
}

func TestTemplateDownloadAndDeleteSurviveReload(t *testing.T) {
	p, path := factsFake(t)
	ctx := context.Background()
	volid, err := p.DownloadTemplate(ctx, "local", "debian-12-standard_12.7-1_amd64.tar.zst")
	if err != nil || volid != "local:vztmpl/debian-12-standard_12.7-1_amd64.tar.zst" {
		t.Fatalf("volid %q, %v", volid, err)
	}
	again := NewPersistentFake(Scenario{}, path)
	f, _ := again.HostFacts(ctx)
	if len(f.Templates) != 2 || f.Node != "pve1" || len(f.Storages) != 1 {
		t.Fatalf("na herladen: %+v", f)
	}
	if err := again.DeleteTemplate(ctx, volid); err != nil {
		t.Fatal(err)
	}
	f, _ = NewPersistentFake(Scenario{}, path).HostFacts(ctx)
	if len(f.Templates) != 1 || f.Templates[0] != "other:vztmpl/x.tar.zst" {
		t.Fatalf("na verwijderen: %+v", f)
	}
}

func TestTemplateDownloadFailureScenarioChangesNothing(t *testing.T) {
	path := filepath.Join(t.TempDir(), FakeHostFile)
	p := NewPersistentFake(Scenario{Fail: map[string]string{"template": "download mislukt"}}, path)
	if _, err := p.DownloadTemplate(context.Background(), "local", "x.tar.zst"); err == nil {
		t.Fatal("expected error")
	}
	if _, err := os.Stat(path); err == nil {
		t.Error("nephost is toch gewijzigd")
	}
}

func TestCheckNetworkReportsDHCPAndNoIPv6(t *testing.T) {
	p, _ := factsFake(t)
	ctx := context.Background()
	if _, err := p.CheckNetwork(ctx, "fosyx-core"); err == nil {
		t.Fatal("onbekende container moet falen")
	}
	spec := ContainerSpec{Name: "fosyx-core", Storage: "local", Bridge: "vmbr0", DHCP: true, MemoryMB: 512, Cores: 1, DiskGB: 8, Template: "t"}
	if err := p.CreateContainer(ctx, spec); err != nil {
		t.Fatal(err)
	}
	st, err := p.CheckNetwork(ctx, "fosyx-core")
	if err != nil || !st.DHCP || !st.IPv6Disabled || len(st.IPv6Addrs) != 0 {
		t.Fatalf("state %+v, %v", st, err)
	}
}
