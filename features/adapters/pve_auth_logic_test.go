package adapters

import (
	"regexp"
	"strings"
	"testing"
)

func TestParseTFAChallenge(t *testing.T) {
	cases := []struct {
		name, ticket string
		want         string
		bad          bool
	}{
		{"totp met recovery", `PVE:!tfa!{"totp":true,"recovery":"available"}::sig`, "recovery,totp", false},
		{"alleen webauthn", `PVE:!tfa!{"webauthn":{"challenge":"x"}}`, "webauthn", false},
		{"yubico en niet-actieve", `PVE:!tfa!{"yubico":true,"totp":false,"challenge":"abc"}`, "yubico", false},
		{"gewoon ticket", "PVE:root@pam:ABCD::sig", "", true},
		{"kapotte json", `PVE:!tfa!{"totp":`, "", true},
	}
	for _, c := range cases {
		got, err := ParseTFAChallenge(c.ticket)
		if c.bad {
			if err == nil || strings.Contains(err.Error(), c.ticket) {
				t.Errorf("%s: err %v", c.name, err)
			}
			continue
		}
		if err != nil || strings.Join(got, ",") != c.want {
			t.Errorf("%s: %v %v", c.name, got, err)
		}
	}
}

func TestTFASupported(t *testing.T) {
	if !TFASupported([]string{"recovery", "totp"}) || TFASupported([]string{"webauthn", "recovery"}) || TFASupported(nil) {
		t.Fatal("alleen totp telt")
	}
}

func TestNewTokenNameIsDeterministicFromReader(t *testing.T) {
	name, err := NewTokenName(strings.NewReader("\x00\x01\x02\x03\x04\x05"))
	if err != nil || name != "fosyx-installer-abcdef" {
		t.Fatalf("%q %v", name, err)
	}
	if _, err := NewTokenName(strings.NewReader("ab")); err == nil {
		t.Fatal("te weinig bytes moet falen")
	}
	if !regexp.MustCompile(`^fosyx-installer-[a-z0-9]{6}$`).MatchString(name) {
		t.Fatal("vorm")
	}
}

func TestTokenIDFor(t *testing.T) {
	if TokenIDFor("root@pam", "fosyx-installer-abc123") != "root@pam!fosyx-installer-abc123" {
		t.Fatal("token-id")
	}
}

func TestSessionNeverPrintsTicket(t *testing.T) {
	s := PVESession{User: "root@pam", Ticket: "TICKETGEHEIM", CSRF: "CSRFGEHEIM"}
	for _, txt := range []string{s.String(), s.GoString()} {
		if strings.Contains(txt, "GEHEIM") {
			t.Fatalf("lek: %q", txt)
		}
	}
}
