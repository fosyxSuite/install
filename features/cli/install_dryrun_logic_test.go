package cli

import (
	"strings"
	"testing"

	"fosyxinstaller/features/hosts"
	"fosyxinstaller/features/installer"
)

func TestDecodeDryRunConfig(t *testing.T) {
	flat := `{"host":"pve.lan","storage":"local-lvm","bridge":"vmbr0","dhcp":false,"ip":"10.0.0.5/24","gateway":"10.0.0.1","name":"fosyx","domain":"example.org","admin_user":"beheerder"}`
	want := dryRunConfig{Host: "pve.lan", Storage: "local-lvm", Bridge: "vmbr0", IP: "10.0.0.5/24", Gateway: "10.0.0.1", Name: "fosyx", Domain: "example.org", AdminUser: "beheerder"}
	got, err := decodeDryRunConfig([]byte(flat))
	if err != nil || got != want {
		t.Fatalf("plat: %+v, %v", got, err)
	}
	nested, err := decodeDryRunConfig([]byte(`{"host":"h","admin":{"username":"jan"}}`))
	if err != nil || nested.AdminUser != "jan" {
		t.Errorf("geneste admin: %+v, %v", nested, err)
	}
	for _, bad := range []string{`{`, `[]`, `{"host":5}`, ``} {
		if _, err := decodeDryRunConfig([]byte(bad)); err == nil {
			t.Errorf("%q moet falen", bad)
		}
	}
}

func TestMergeDryRunConfig(t *testing.T) {
	file := dryRunConfig{Host: "a", Name: "uit-bestand", Domain: "d", DHCP: true}
	flags := dryRunConfig{Name: "uit-vlag", Host: "genegeerd"}
	got := mergeDryRunConfig(file, flags, map[string]bool{"name": true})
	if got.Name != "uit-vlag" || got.Host != "a" || got.Domain != "d" || !got.DHCP {
		t.Errorf("merge: %+v", got)
	}
	got = mergeDryRunConfig(file, dryRunConfig{}, map[string]bool{"dhcp": true, "domain": true})
	if got.DHCP || got.Domain != "" {
		t.Errorf("expliciete lege waarde wint: %+v", got)
	}
}

func TestDryRunKeuzes(t *testing.T) {
	k := dryRunKeuzes(dryRunConfig{Host: "h", Storage: "s", Bridge: "b", IP: "1.2.3.4/24", Gateway: "g", Name: "n", Domain: "d", AdminUser: "adm"})
	want := installer.DryRunKeuzes{Host: "h", Opslag: "s", Bridge: "b", IP: "1.2.3.4/24", Gateway: "g", Naam: "n", Domein: "d", Beheerder: "adm"}
	if k != want {
		t.Errorf("keuzes: %+v", k)
	}
	if k := dryRunKeuzes(dryRunConfig{DHCP: true, IP: "1.2.3.4/24"}); !k.DHCP || k.IP != "" {
		t.Errorf("dhcp: %+v", k)
	}
}

func TestDryRunReportAndFormat(t *testing.T) {
	checks := []hosts.PreflightCheck{{Name: "cpu", Outcome: "ok", Message: "4 kernen"}, {Name: "geheugen", Outcome: "fout", Message: "te weinig"}}
	steps := []installer.DryRunStap{{Nummer: 1, Naam: "Container aanmaken", Omschrijving: "Maakt aan.", Parameters: map[string]string{"naam": "fosyx", "host": "h"}}, {Nummer: 2, Naam: "Gezondheidscontrole", Omschrijving: "Controleert."}}
	rep := dryRunReportFor(checks, steps, func(s string) string { return s })
	if len(rep.Preflight) != 2 || rep.Preflight[1].Uitkomst != "fout" || len(rep.Stappen) != 2 || rep.Stappen[1].Parameters == nil {
		t.Fatalf("rapport: %+v", rep)
	}
	empty := dryRunReportFor(nil, nil, func(s string) string { return s })
	if empty.Preflight == nil || empty.Stappen == nil {
		t.Error("lijsten mogen niet nil zijn")
	}
	text := formatDryRun(rep, translations("nl"))
	for _, want := range []string{"Preflight", "geheugen", "te weinig", "Stappen", "1. Container aanmaken", "Maakt aan.", "host=h, naam=fosyx", "2. Gezondheidscontrole", "(geen parameters)"} {
		if !strings.Contains(text, want) {
			t.Errorf("mist %q in:\n%s", want, text)
		}
	}
	if strings.Index(text, "Preflight") > strings.Index(text, "1. Container") {
		t.Error("preflight komt eerst")
	}
}

func TestDryRunRequested(t *testing.T) {
	if !dryRunRequested([]string{"--config", "x", "--dry-run"}) || dryRunRequested([]string{"--config", "x"}) {
		t.Error("dryRunRequested")
	}
}
