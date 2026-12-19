package installer

import (
	"strings"
	"testing"

	"fosyxinstaller/features/adapters"
)

const gb = int64(1) << 30

func stor(name string, active bool, free int64, content ...string) adapters.Storage {
	return adapters.Storage{Name: name, Type: "dir", Content: content, FreeBytes: free, Active: active}
}

func TestChooseStorageTakesFirstSuitable(t *testing.T) {
	list := []adapters.Storage{
		stor("iso", true, 50*gb, "iso"),
		stor("small", true, 2*gb, "rootdir"),
		stor("off", false, 50*gb, "rootdir"),
		stor("data", true, 20*gb, "rootdir", "vztmpl"),
		stor("data2", true, 30*gb, "rootdir"),
	}
	got, err := ChooseStorage(list, 8*gb)
	if err != nil || got != "data" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestChooseStorageErrorExplainsEachStorage(t *testing.T) {
	list := []adapters.Storage{stor("local", true, 50*gb, "iso"), stor("data", true, 2*gb, "rootdir")}
	_, err := ChooseStorage(list, 8*gb)
	if err == nil {
		t.Fatal("expected error")
	}
	for _, w := range []string{"local", "rootdir", "data", "8 GB"} {
		if !strings.Contains(err.Error(), w) {
			t.Errorf("missing %q in %q", w, err)
		}
	}
	if _, err := ChooseStorage(nil, gb); err == nil {
		t.Fatal("empty list must fail")
	}
}

func TestChooseBridge(t *testing.T) {
	got, err := ChooseBridge([]adapters.Bridge{{Name: "vmbr1"}, {Name: "vmbr0"}})
	if err != nil || got != "vmbr0" {
		t.Fatalf("got %q, %v", got, err)
	}
	_, err = ChooseBridge([]adapters.Bridge{{Name: "vmbr1"}})
	if err == nil || !strings.Contains(err.Error(), "vmbr0") || !strings.Contains(err.Error(), "vmbr1") {
		t.Fatalf("bad error: %v", err)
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
	if NeedsTemplateDownload([]string{"local:vztmpl/debian-12-standard_12.7-1_amd64.tar.zst"}) {
		t.Error("present template must be skipped")
	}
}

func TestBuildAutoChoiceAndOutput(t *testing.T) {
	st := []adapters.Storage{stor("data", true, 20*gb, "rootdir")}
	br := []adapters.Bridge{{Name: "vmbr0"}}
	c, err := BuildAutoChoice("pve1", st, br, []int{100}, 8*gb)
	if err != nil {
		t.Fatal(err)
	}
	want := AutoChoice{Node: "pve1", Storage: "data", Bridge: "vmbr0", VMID: 101, Name: "fosyx-core", Template: "debian-12", IPv4: "dhcp"}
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
	for _, w := range []string{`"node":"pve1"`, `"storage":"data"`, `"vmid":101`, `"name":"fosyx-core"`} {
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
