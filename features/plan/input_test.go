package plan

import (
	"reflect"
	"strings"
	"testing"
)

func TestParseBestandJSONAndYAML(t *testing.T) {
	want := map[string]string{"host": "pve1", "dhcp": "true", "name": "fosyx-core"}
	cases := map[string]string{
		"json":  `{"host":"pve1","dhcp":true,"name":"fosyx-core"}`,
		"yaml":  "# plan\nhost: pve1\ndhcp: true  # via DHCP\nname: \"fosyx-core\"\n\n",
		"yaml2": "host: 'pve1'\ndhcp: true\nname: fosyx-core",
	}
	for name, in := range cases {
		got, err := ParseBestand([]byte(in))
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %v, %v", name, got, err)
		}
	}
	if got, err := ParseBestand(nil); err != nil || len(got) != 0 {
		t.Errorf("leeg: %v %v", got, err)
	}
}

func TestParseBestandErrors(t *testing.T) {
	for in, want := range map[string]string{
		`{"host": `:          "",
		`{"kleur":"rood"}`:   "kleur",
		"kleur: rood":        "kleur",
		"host:\n  - a":       "",
		"geen sleutelwaarde": "",
	} {
		_, err := ParseBestand([]byte(in))
		wantUsage(t, err, want)
	}
}

func TestMergeInvoerFlagWinsOverFile(t *testing.T) {
	got := MergeInvoer(map[string]string{"host": "a", "name": "n"}, map[string]string{"host": "b"})
	if got["host"] != "b" || got["name"] != "n" {
		t.Errorf("got %v", got)
	}
}

func TestKeuzesUitInvoer(t *testing.T) {
	k, err := KeuzesUitInvoer(map[string]string{"host": "h", "storage": "s", "bridge": "b", "dhcp": "true", "name": "n", "domain": "d.nl", "ip": "1.2.3.4/24", "gateway": "1.2.3.1"})
	want := Keuzes{Host: "h", Opslag: "s", Bridge: "b", DHCP: true, IP: "1.2.3.4/24", Gateway: "1.2.3.1", Naam: "n", Domein: "d.nl"}
	if err != nil || k != want {
		t.Errorf("got %+v, %v", k, err)
	}
	k, err = KeuzesUitInvoer(map[string]string{})
	if err != nil || k != (Keuzes{}) {
		t.Errorf("leeg: %+v %v", k, err)
	}
	_, err = KeuzesUitInvoer(map[string]string{"dhcp": "misschien"})
	wantUsage(t, err, "dhcp")
}

func TestMissingFlags(t *testing.T) {
	if got := MissingFlags(Keuzes{}); !reflect.DeepEqual(got, []string{"--host", "--storage", "--bridge", "--name", "--domain", "--dhcp of --ip"}) {
		t.Errorf("got %v", got)
	}
	full := Keuzes{Host: "h", Opslag: "s", Bridge: "b", DHCP: true, Naam: "n", Domein: "d"}
	if got := MissingFlags(full); len(got) != 0 {
		t.Errorf("got %v", got)
	}
	full.Naam = ""
	if got := MissingFlags(full); !reflect.DeepEqual(got, []string{"--name"}) {
		t.Errorf("got %v", got)
	}
}

func TestCheckKeuzes(t *testing.T) {
	ok := Keuzes{Host: "pve1", Opslag: "local-lvm", Bridge: "vmbr0", DHCP: true, Naam: "fosyx-core", Domein: "fosyx.example"}
	if err := CheckKeuzes(ok); err != nil {
		t.Fatal(err)
	}
	noName := ok
	noName.Naam = ""
	wantUsage(t, CheckKeuzes(noName), "--name")
	badIP := ok
	badIP.DHCP, badIP.IP = false, "abc"
	wantUsage(t, CheckKeuzes(badIP), "192.168.1.50/24")
	badName := ok
	badName.Naam = "-x_"
	wantUsage(t, CheckKeuzes(badName), "hostnaam-regels")
	badDomain := ok
	badDomain.Domein = "a..b"
	wantUsage(t, CheckKeuzes(badDomain), "fosyx.example")
}

func TestFormatPlan(t *testing.T) {
	labels := map[string]string{"planHeading": "Plan", "planLabelHost": "Host", "planLabelStorage": "Opslag", "planLabelBridge": "Bridge",
		"planLabelNetwork": "Netwerk", "planLabelGateway": "Gateway", "planLabelName": "Naam", "planLabelDomain": "Domein", "planDHCP": "DHCP"}
	k := Keuzes{Host: "pve1", Opslag: "local-lvm", Bridge: "vmbr0", DHCP: true, Naam: "fosyx-core", Domein: "fosyx.example"}
	out := FormatPlan(k, labels)
	for _, s := range []string{"Plan\n", "Host", "pve1", "local-lvm", "vmbr0", "DHCP", "fosyx-core", "fosyx.example"} {
		if !strings.Contains(out, s) {
			t.Errorf("mist %q in %q", s, out)
		}
	}
	if strings.Contains(out, "Gateway") || !strings.HasSuffix(out, "\n") {
		t.Errorf("onverwacht: %q", out)
	}
	k.DHCP, k.IP, k.Gateway = false, "10.0.0.5/24", "10.0.0.1"
	out = FormatPlan(k, labels)
	if !strings.Contains(out, "10.0.0.5/24") || !strings.Contains(out, "Gateway") || !strings.Contains(out, "10.0.0.1") {
		t.Errorf("statisch: %q", out)
	}
}
