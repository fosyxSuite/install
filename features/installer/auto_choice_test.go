package installer

import (
	"strings"
	"testing"

	"fosyxinstaller/features/adapters"
)

const gb = int64(1) << 30

func stor(name string, active bool, free int64, content ...string) adapters.Storage {
	return adapters.Storage{Name: name, Active: active, FreeBytes: free, Content: content}
}

func TestChooseStorage(t *testing.T) {
	st := []adapters.Storage{
		stor("local", true, 50*gb, "vztmpl"),
		stor("small", true, 2*gb, "rootdir"),
		stor("data", true, 20*gb, "rootdir"),
	}
	got, err := ChooseStorage(st, 8*gb)
	if err != nil || got != "data" {
		t.Fatalf("got %q, %v", got, err)
	}
	_, err = ChooseStorage(st[:2], 8*gb)
	if err == nil || !strings.Contains(err.Error(), "opslag local: geen rootdir") || !strings.Contains(err.Error(), "opslag small: 2 GB vrij, 8 GB nodig") {
		t.Fatalf("err = %v", err)
	}
	if _, err := ChooseStorage(nil, gb); err == nil {
		t.Error("lege lijst moet falen")
	}
}

func TestChooseBridge(t *testing.T) {
	got, err := ChooseBridge([]adapters.Bridge{{Name: "vmbr1"}, {Name: "vmbr0"}})
	if err != nil || got != "vmbr0" {
		t.Fatalf("got %q, %v", got, err)
	}
	_, err = ChooseBridge([]adapters.Bridge{{Name: "vmbr1"}})
	if err == nil || !strings.Contains(err.Error(), "vmbr0 ontbreekt") || !strings.Contains(err.Error(), "vmbr1") {
		t.Fatalf("err = %v", err)
	}
}

func TestLowestFreeVMID(t *testing.T) {
	cases := []struct {
		used []int
		want int
	}{
		{nil, 100}, {[]int{100, 101, 103}, 102}, {[]int{5, 100}, 101}, {[]int{101}, 100},
	}
	for _, c := range cases {
		if got := LowestFreeVMID(c.used); got != c.want {
			t.Errorf("%v: got %d want %d", c.used, got, c.want)
		}
	}
}

func TestNeedsTemplateDownload(t *testing.T) {
	if NeedsTemplateDownload([]string{"local:vztmpl/ubuntu-22.04-standard.tar.zst"}) != true {
		t.Error("missing template must download")
	}
	if NeedsTemplateDownload([]string{"local:vztmpl/debian-12-standard_12.7-1_amd64.tar.zst"}) != true {
		t.Error("debian 12 is not the wanted template")
	}
	if NeedsTemplateDownload([]string{"local:vztmpl/debian-13-standard_13.0-1_amd64.tar.zst"}) {
		t.Error("present template must be skipped")
	}
}

func TestTemplateIsDebian13(t *testing.T) {
	if !strings.Contains(TemplateFile, "debian-13") || !strings.Contains(TemplateVolID("data"), "data:vztmpl/debian-13") {
		t.Errorf("template = %s", TemplateVolID("data"))
	}
}

func TestBuildAutoChoiceAndOutput(t *testing.T) {
	st := []adapters.Storage{stor("data", true, 20*gb, "rootdir")}
	br := []adapters.Bridge{{Name: "vmbr0"}}
	c, err := BuildAutoChoice("pve1", st, br, []int{100}, 8*gb)
	if err != nil {
		t.Fatal(err)
	}
	want := AutoChoice{Node: "pve1", Storage: "data", Bridge: "vmbr0", VMID: 101, Name: "fosyx-core", Template: "debian-13", IPv4: "dhcp", IPMode: "dhcp"}
	if c != want {
		t.Fatalf("got %+v", c)
	}
	lines := strings.Join(FormatChoiceLines(c), "\n")
	for _, w := range []string{"node: pve1", "opslag: data", "bridge: vmbr0", "container-id: 101", "naam: fosyx-core", "DHCP, alleen IPv4"} {
		if !strings.Contains(lines, w) {
			t.Errorf("missing %q", w)
		}
	}
	js, err := ChoiceJSON(c)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{`"node":"pve1"`, `"storage":"data"`, `"vmid":101`, `"name":"fosyx-core"`, `"ip_mode":"dhcp"`} {
		if !strings.Contains(string(js), w) {
			t.Errorf("json missing %q: %s", w, js)
		}
	}
	if strings.Contains(strings.ToLower(string(js)), "password") {
		t.Error("json has password")
	}
}

func TestBuildAutoChoiceFailsBeforeCreatingAnything(t *testing.T) {
	br := []adapters.Bridge{{Name: "vmbr0"}}
	if _, err := BuildAutoChoice("pve1", nil, br, nil, gb); err == nil {
		t.Error("no storage must fail")
	}
	st := []adapters.Storage{stor("data", true, 20*gb, "rootdir")}
	if _, err := BuildAutoChoice("pve1", st, nil, nil, gb); err == nil {
		t.Error("no bridge must fail")
	}
}

func TestCheckGivenNamesMissingStorageAndBridge(t *testing.T) {
	f := adapters.HostFacts{
		Storages: []adapters.Storage{stor("local-lvm", true, 50*gb, "rootdir")},
		Bridges:  []adapters.Bridge{{Name: "vmbr0"}},
	}
	if err := CheckGiven(f, "local-lvm", "vmbr0"); err != nil {
		t.Fatalf("bestaande namen: %v", err)
	}
	if err := CheckGiven(f, "", ""); err != nil {
		t.Fatalf("lege namen worden overgeslagen: %v", err)
	}
	err := CheckGiven(f, "nietbestaand", "vmbr0")
	if err == nil || !strings.Contains(err.Error(), "nietbestaand") || !strings.Contains(err.Error(), "local-lvm") {
		t.Fatalf("opslag: %v", err)
	}
	err = CheckGiven(f, "local-lvm", "vmbr9")
	if err == nil || !strings.Contains(err.Error(), "vmbr9") || !strings.Contains(err.Error(), "vmbr0") {
		t.Fatalf("bridge: %v", err)
	}
	err = CheckGiven(adapters.HostFacts{}, "x", "y")
	if err == nil || !strings.Contains(err.Error(), "opslag x") || !strings.Contains(err.Error(), "bridge y") || !strings.Contains(err.Error(), "aanwezig: geen") {
		t.Fatalf("beide: %v", err)
	}
}

func TestResolveChoiceKeepsGivenValuesAndSetsDHCP(t *testing.T) {
	f := adapters.HostFacts{Node: "pve", UsedVMIDs: []int{100}}
	c, err := ResolveChoice(f, "data", "vmbr3", "mijn")
	if err != nil {
		t.Fatal(err)
	}
	if c.Storage != "data" || c.Bridge != "vmbr3" || c.Name != "mijn" || c.VMID != 101 ||
		c.IPMode != "dhcp" || c.IPv4 != "dhcp" || c.IPv6 || c.Template != TemplateFile {
		t.Fatalf("got %+v", c)
	}
}
