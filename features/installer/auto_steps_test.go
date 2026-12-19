package installer

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"fosyxinstaller/features/adapters"
)

type fakeFacts struct {
	templates  []string
	downloaded []string
	deleted    []string
	failGet    bool
}

func (f *fakeFacts) HostFacts(ctx context.Context) (adapters.HostFacts, error) {
	if f.failGet {
		return adapters.HostFacts{}, errors.New("kapot")
	}
	return adapters.HostFacts{Templates: f.templates}, nil
}

func (f *fakeFacts) DownloadTemplate(ctx context.Context, storage, file string) (string, error) {
	f.downloaded = append(f.downloaded, storage+":vztmpl/"+file)
	return storage + ":vztmpl/" + file, nil
}

func (f *fakeFacts) DeleteTemplate(ctx context.Context, volid string) error {
	f.deleted = append(f.deleted, volid)
	return nil
}

func TestTemplateStepDownloadsWhenMissingAndUndoDeletes(t *testing.T) {
	api := &fakeFacts{}
	step := NewTemplateStep(api, "local", TemplateFile, false)
	c, err := step.Run(context.Background())
	if err != nil || !c.Made || len(api.downloaded) != 1 || api.downloaded[0] != TemplateVolID("local") {
		t.Fatalf("created %+v, err %v, downloaded %v", c, err, api.downloaded)
	}
	if err := step.Undo(context.Background(), c); err != nil || len(api.deleted) != 1 {
		t.Fatalf("undo: %v, %v", err, api.deleted)
	}
}

func TestTemplateStepSkipsWhenPresentAndNeverDeletesExisting(t *testing.T) {
	api := &fakeFacts{templates: []string{TemplateVolID("local")}}
	step := NewTemplateStep(api, "local", TemplateFile, true)
	c, err := step.Run(context.Background())
	if err != nil || c.Made || len(api.downloaded) != 0 {
		t.Fatalf("created %+v, err %v", c, err)
	}
	if err := step.Undo(context.Background(), c); err != nil || len(api.deleted) != 0 {
		t.Fatalf("bestaand template mag niet weg: %v %v", err, api.deleted)
	}
	if ok, err := step.Check(context.Background()); !ok || err != nil {
		t.Errorf("check: %v %v", ok, err)
	}
}

type fakeNet struct {
	st  adapters.NetworkState
	err error
}

func (f fakeNet) CheckNetwork(ctx context.Context, name string) (adapters.NetworkState, error) {
	return f.st, f.err
}

func TestNetworkStepRequiresDHCPAndNoIPv6(t *testing.T) {
	good := adapters.NetworkState{DHCP: true, IPv6Disabled: true}
	cases := []struct {
		name string
		net  fakeNet
		want string // "" = geen fout
	}{
		{"goed", fakeNet{st: good}, ""},
		{"geen dhcp", fakeNet{st: adapters.NetworkState{IPv6Disabled: true}}, "DHCP"},
		{"ipv6 adres", fakeNet{st: adapters.NetworkState{DHCP: true, IPv6Disabled: true, IPv6Addrs: []string{"fe80::1"}}}, "IPv6"},
		{"ipv6 aan", fakeNet{st: adapters.NetworkState{DHCP: true}}, "IPv6"},
		{"fout", fakeNet{err: errors.New("weg")}, "netwerk controleren mislukt"},
	}
	for _, c := range cases {
		_, err := NewNetworkStep(c.net, "fosyx-core").Run(context.Background())
		if (c.want == "") != (err == nil) || err != nil && !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err %v, want %q", c.name, err, c.want)
		}
		if err != nil && strings.Contains(err.Error(), "fe80") {
			t.Errorf("%s: adres in melding", c.name)
		}
	}
}

type flakyCore struct {
	adapters.Core
	failures int
}

func (c *flakyCore) Health(ctx context.Context) error {
	if c.failures > 0 {
		c.failures--
		return errors.New("nog niet")
	}
	return nil
}

func TestHealthStepWaitsUntilGreen(t *testing.T) {
	var slept time.Duration
	step := NewHealthStep(&flakyCore{failures: 3}, HealthTimeout, func(d time.Duration) { slept += d })
	if _, err := step.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if slept != 3*HealthInterval {
		t.Errorf("slept %v", slept)
	}
}

func TestHealthStepFailsAfterTimeout(t *testing.T) {
	var slept time.Duration
	step := NewHealthStep(&flakyCore{failures: 1000}, 120*time.Second, func(d time.Duration) { slept += d })
	_, err := step.Run(context.Background())
	if err == nil || !strings.Contains(err.Error(), "gezondheidscontrole") || !strings.Contains(err.Error(), "120") {
		t.Fatalf("err %v", err)
	}
	if slept < 120*time.Second || slept > 124*time.Second {
		t.Errorf("slept %v", slept)
	}
}

func TestInsertAfterPlacesStepAndKeepsOriginal(t *testing.T) {
	steps := []Step{{Name: "a"}, {Name: "b"}}
	got := InsertAfter(steps, "a", Step{Name: "x"})
	if len(got) != 3 || got[1].Name != "x" || len(steps) != 2 {
		t.Fatalf("got %+v", got)
	}
	if got := InsertAfter(steps, "zzz", Step{Name: "x"}); got[2].Name != "x" {
		t.Errorf("zonder match aan het einde: %+v", got)
	}
}

func TestResolveChoiceGivenValuesWinAndLowestID(t *testing.T) {
	f := adapters.HostFacts{
		Node:      "pve2",
		Storages:  []adapters.Storage{stor("local", true, 50*gb, "rootdir", "vztmpl")},
		Bridges:   []adapters.Bridge{{Name: "vmbr0"}},
		UsedVMIDs: []int{100, 101},
	}
	c, err := ResolveChoice(f, "", "", "")
	if err != nil || c.Node != "pve2" || c.Storage != "local" || c.Bridge != "vmbr0" || c.VMID != 102 || c.Name != "fosyx-core" || c.Template != TemplateFile {
		t.Fatalf("choice %+v, err %v", c, err)
	}
	c, err = ResolveChoice(f, "mijn-opslag", "vmbr9", "eigen")
	if err != nil || c.Storage != "mijn-opslag" || c.Bridge != "vmbr9" || c.Name != "eigen" {
		t.Fatalf("gegeven waarden gaan voor: %+v, %v", c, err)
	}
}

func TestResolveChoiceReportsEveryStorageAndBridge(t *testing.T) {
	f := adapters.HostFacts{
		Storages: []adapters.Storage{stor("backup", true, 50*gb, "backup"), stor("local", true, 3*gb, "rootdir")},
		Bridges:  []adapters.Bridge{{Name: "vmbr1"}},
	}
	_, err := ResolveChoice(f, "", "", "")
	if err == nil {
		t.Fatal("expected error")
	}
	for _, w := range []string{"opslag backup: geen rootdir", "opslag local: 3 GB vrij, 8 GB nodig", "bridge vmbr0 ontbreekt; aanwezig: vmbr1"} {
		if !strings.Contains(err.Error(), w) {
			t.Errorf("mist %q in %q", w, err)
		}
	}
	if !strings.Contains(FormatChoiceLine(AutoChoice{Node: "n", Storage: "s", Bridge: "vmbr0", VMID: 7, Name: "fosyx-core", Template: "t"}),
		"keuze: node=n opslag=s bridge=vmbr0 id=7 naam=fosyx-core template=t") {
		t.Error("keuzeregel klopt niet")
	}
}
