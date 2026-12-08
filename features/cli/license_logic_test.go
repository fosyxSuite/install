package cli

import (
	"errors"
	"strings"
	"testing"

	"fosyxinstaller/features/hosts"
	"fosyxinstaller/features/license"
)

func TestFormatLicenseShowsCustomerExpiryAndNodes(t *testing.T) {
	got := formatLicense(license.License{Customer: "Acme", Expires: "2030-06-15", MaxNodes: 3}, licenseMessages("nl"))
	for _, want := range []string{"Acme", "2030-06-15", "3"} {
		if !strings.Contains(got, want) {
			t.Errorf("mist %q in %q", want, got)
		}
	}
	if !strings.HasSuffix(got, "\n") {
		t.Error("geen slot-newline")
	}
}

func TestLicenseReasonMapsEveryError(t *testing.T) {
	msg := licenseMessages("nl")
	cases := map[error]string{
		license.ErrNoPublicKey: "APP_LICENSE_PUBKEY", license.ErrSignature: "handtekening",
		license.ErrExpired: "verlopen", license.ErrFormat: "payload.handtekening",
	}
	for err, want := range cases {
		if got := licenseReason(err, msg); !strings.Contains(got, want) {
			t.Errorf("%v: %q", err, got)
		}
	}
}

func TestHostAddFailureMentionsLicenseKeyWithoutLicense(t *testing.T) {
	msg := licenseMessages("nl")
	got := hostAddFailure(hosts.ErrHostLimit, "pve2", msg)
	if !strings.Contains(got, "licentiesleutel") || !strings.Contains(got, "één host") {
		t.Errorf("zonder licentie: %q", got)
	}
	if got := hostAddFailure(hosts.ErrLicenseLimit, "pve3", msg); !strings.Contains(got, "licentiesleutel") {
		t.Errorf("licentielimiet: %q", got)
	}
	if got := hostAddFailure(errors.New("x"), "p", msg); got == "" {
		t.Error("lege melding")
	}
}
