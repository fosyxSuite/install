package installer

import (
	"reflect"
	"strings"
	"testing"
)

func dryKeuzes() DryRunKeuzes {
	return DryRunKeuzes{
		Host: "pve1", Opslag: "local-lvm", Bridge: "vmbr0",
		IP: "192.168.1.50/24", Gateway: "192.168.1.1",
		Naam: "core", Domein: "fosyx.example", Beheerder: "admin",
		Wachtwoord: "geheim-wachtwoord-1", Token: "tok-abc-123", Sleutel: "sleutel-xyz-789",
	}
}

func TestBuildDryRunFiveStepsInOrder(t *testing.T) {
	steps := BuildDryRun(dryKeuzes())
	if len(steps) != 5 {
		t.Fatalf("want 5 steps, got %d", len(steps))
	}
	for i, s := range steps {
		if s.Nummer != i+1 {
			t.Errorf("step %d has number %d", i, s.Nummer)
		}
		if s.Naam == "" || s.Omschrijving == "" || s.Parameters == nil {
			t.Errorf("step %d incomplete: %+v", i+1, s)
		}
	}
	p := steps[0].Parameters
	for k, want := range map[string]string{"host": "pve1", "opslag": "local-lvm", "bridge": "vmbr0", "ip": "192.168.1.50/24", "naam": "core", "domein": "fosyx.example"} {
		if p[k] != want {
			t.Errorf("step 1 %s = %q, want %q", k, p[k], want)
		}
	}
	if steps[3].Parameters["gebruikersnaam"] != "admin" {
		t.Errorf("step 4 params: %v", steps[3].Parameters)
	}
}

func TestBuildDryRunNeverContainsSecrets(t *testing.T) {
	steps := BuildDryRun(dryKeuzes())
	for _, s := range steps {
		all := s.Naam + " " + s.Omschrijving
		for k, v := range s.Parameters {
			all += " " + k + "=" + v
		}
		for _, secret := range []string{"geheim-wachtwoord-1", "tok-abc-123", "sleutel-xyz-789"} {
			if strings.Contains(all, secret) {
				t.Errorf("step %d contains secret %q", s.Nummer, secret)
			}
		}
	}
	if steps[3].Parameters["wachtwoord"] != "***" {
		t.Errorf("want *** for password, got %v", steps[3].Parameters)
	}
	if steps[2].Parameters["token"] != "***" {
		t.Errorf("want *** for token, got %v", steps[2].Parameters)
	}
}

func TestBuildDryRunDHCPShowsIPDHCP(t *testing.T) {
	k := dryKeuzes()
	k.DHCP, k.IP, k.Gateway = true, "", ""
	steps := BuildDryRun(k)
	if steps[0].Parameters["ip"] != "dhcp" {
		t.Errorf("ip = %q, want dhcp", steps[0].Parameters["ip"])
	}
}

func TestBuildDryRunIsRepeatableAndDoesNotChangeInput(t *testing.T) {
	k := dryKeuzes()
	before := k
	a := BuildDryRun(k)
	b := BuildDryRun(k)
	if !reflect.DeepEqual(a, b) {
		t.Errorf("two calls differ")
	}
	if k != before {
		t.Errorf("input changed")
	}
}
