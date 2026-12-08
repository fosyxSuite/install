package cli

import (
	"strings"
	"testing"

	"fosyxinstaller/features/adapters"
)

func TestWizardDefaultsComeFromHost(t *testing.T) {
	st := []adapters.Storage{{Name: "backup", Content: []string{"backup"}}, {Name: "local-lvm", Content: []string{"rootdir", "images"}}}
	br := []adapters.Bridge{{Name: "vmbr0"}, {Name: "vmbr1"}}
	a := wizardDefaults(st, br, []string{"pve9"})
	if a.Storage != "local-lvm" || a.Bridge != "vmbr0" || a.Host != "pve9" || !a.DHCP ||
		a.Name != wizardDefaultName || a.Domain != wizardDefaultDomain || a.AdminUser != wizardDefaultAdmin {
		t.Fatalf("%+v", a)
	}
	e := wizardDefaults(nil, nil, nil)
	if e.Host != "pve1" || e.Storage != "" || e.Bridge != "" {
		t.Fatalf("%+v", e)
	}
}

func TestPickOption(t *testing.T) {
	opts := []string{"local-lvm", "Vmbr0"}
	tests := []struct {
		in, def, want string
		ok            bool
	}{
		{"", "local-lvm", "local-lvm", true},
		{"2", "", "Vmbr0", true},
		{"vmbr0", "", "Vmbr0", true},
		{"3", "", "", false},
		{"nope", "", "", false},
	}
	for _, c := range tests {
		got, ok := pickOption(c.in, opts, c.def)
		if got != c.want || ok != c.ok {
			t.Errorf("%q: %q %v", c.in, got, ok)
		}
	}
	if v, ok := pickOption(" x ", nil, ""); v != "x" || !ok {
		t.Errorf("vrije tekst: %q %v", v, ok)
	}
}

func TestParseYesNo(t *testing.T) {
	tests := []struct {
		in       string
		def, yes bool
		ok       bool
	}{
		{"ja", false, true, true}, {"J", false, true, true}, {"Yes", false, true, true},
		{"nee", true, false, true}, {"n", true, false, true}, {"", true, true, true},
		{"", false, false, true}, {"misschien", false, false, false},
	}
	for _, c := range tests {
		yes, ok := parseYesNo(c.in, c.def)
		if yes != c.yes || ok != c.ok {
			t.Errorf("%q: %v %v", c.in, yes, ok)
		}
	}
}

func TestWizardConfigHasNoPassword(t *testing.T) {
	a := wizardAnswers{Host: "pve1", Storage: "s", Bridge: "b", DHCP: true, Name: "n", Domain: "d.nl",
		AdminUser: "adm", AdminPassword: "Geheim!123"}
	cfg := wizardConfig(a)
	if cfg.Host != "pve1" || cfg.Admin.Username != "adm" || !cfg.DHCP || cfg.IP != "" {
		t.Fatalf("%+v", cfg)
	}
	data, err := wizardConfigJSON(cfg)
	if err != nil || strings.Contains(string(data), "Geheim") || !strings.HasSuffix(string(data), "\n") {
		t.Fatalf("%q %v", data, err)
	}
}

func TestWizardConfigStaticIP(t *testing.T) {
	cfg := wizardConfig(wizardAnswers{Host: "h", IP: "192.168.1.50/24", Name: "n"})
	if cfg.DHCP || cfg.IP != "192.168.1.50/24" {
		t.Fatalf("%+v", cfg)
	}
}
