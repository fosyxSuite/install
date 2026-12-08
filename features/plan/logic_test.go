package plan

import (
	"strings"
	"testing"

	"fosyxinstaller/features/adapters"
)

func wantUsage(t *testing.T, err error, contains string) {
	t.Helper()
	if err == nil {
		t.Fatalf("verwachtte een fout met %q", contains)
	}
	if adapters.ExitCode(err) != 2 {
		t.Errorf("exitcode = %d, wil 2 (%v)", adapters.ExitCode(err), err)
	}
	if !strings.Contains(err.Error(), contains) {
		t.Errorf("fout %q mist %q", err, contains)
	}
}

func TestValidateNaam(t *testing.T) {
	for _, ok := range []string{"fosyx-core", "a", "Core1", strings.Repeat("a", 63)} {
		if err := ValidateNaam(ok); err != nil {
			t.Errorf("%q: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "-fosyx_", "-a", "a-", "a_b", "a b", strings.Repeat("a", 64)} {
		wantUsage(t, ValidateNaam(bad), "hostnaam-regels")
	}
}

func TestValidateDomein(t *testing.T) {
	for _, ok := range []string{"fosyx.example", "localhost", "a-b.c1.nl"} {
		if err := ValidateDomein(ok); err != nil {
			t.Errorf("%q: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "fosyx..example", "-x.example", "x_y.example", "fosyx.example.", "a b.nl"} {
		wantUsage(t, ValidateDomein(bad), "domein")
	}
}

func TestValidateNetwerk(t *testing.T) {
	fixed := Keuzes{IP: "192.168.1.50/24", Gateway: "192.168.1.1"}
	if err := ValidateNetwerk(fixed); err != nil {
		t.Errorf("vast ip: %v", err)
	}
	if err := ValidateNetwerk(Keuzes{DHCP: true}); err != nil {
		t.Errorf("dhcp: %v", err)
	}
	wantUsage(t, ValidateNetwerk(Keuzes{IP: "abc", Gateway: "192.168.1.1"}), "192.168.1.50/24")
	wantUsage(t, ValidateNetwerk(Keuzes{Gateway: "192.168.1.1"}), "CIDR")
	wantUsage(t, ValidateNetwerk(Keuzes{DHCP: true, IP: "192.168.1.50/24"}), "dhcp")
	wantUsage(t, ValidateNetwerk(Keuzes{DHCP: true, Gateway: "192.168.1.1"}), "dhcp")
	wantUsage(t, ValidateNetwerk(Keuzes{IP: "192.168.1.50/24"}), "gateway")
	wantUsage(t, ValidateNetwerk(Keuzes{IP: "192.168.1.50/24", Gateway: "10.0.0.1"}), "subnet")
	wantUsage(t, ValidateNetwerk(Keuzes{IP: "192.168.1.50/24", Gateway: "x"}), "gateway")
}
