package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"fosyxinstaller/features/hosts"
	"fosyxinstaller/features/license"
)

// formatLicense geeft de tekst voor een geldige licentie: fmt.Sprintf(msg["licenseInfo"], klant,
// vervaldatum, max nodes). Eindigt op "\n".
func formatLicense(l license.License, msg messages) string {
	s := fmt.Sprintf(msg["licenseInfo"], l.Customer, l.Expires, l.MaxNodes)
	if !strings.HasSuffix(s, "\n") {
		s += "\n"
	}
	return s
}

// licenseReason zet een fout van het license-pakket om in de reden-tekst (errors.Is):
// ErrNoPublicKey -> licenseReasonKey, ErrFormat -> licenseReasonFormat, ErrSignature -> licenseReasonSig,
// ErrExpired -> licenseReasonExpired, ErrInvalid -> licenseReasonData, ErrNoLicense -> licenseReasonNone,
// anders err.Error().
func licenseReason(err error, msg messages) string {
	keys := []struct {
		target error
		key    string
	}{
		{license.ErrNoPublicKey, "licenseReasonKey"}, {license.ErrFormat, "licenseReasonFormat"},
		{license.ErrSignature, "licenseReasonSig"}, {license.ErrExpired, "licenseReasonExpired"},
		{license.ErrInvalid, "licenseReasonData"}, {license.ErrNoLicense, "licenseReasonNone"},
	}
	for _, k := range keys {
		if errors.Is(err, k.target) {
			return msg[k.key]
		}
	}
	return err.Error()
}

// hostAddFailure is hostFailure voor 'host add': ErrHostLimit -> msg["hostLimitNoLicense"],
// ErrLicenseLimit -> msg["hostLimitLicense"], anders hostFailure(err, name, msg).
func hostAddFailure(err error, name string, msg messages) string {
	switch {
	case errors.Is(err, hosts.ErrHostLimit):
		return msg["hostLimitNoLicense"]
	case errors.Is(err, hosts.ErrLicenseLimit):
		return msg["hostLimitLicense"]
	}
	return hostFailure(err, name, msg)
}

// hostLimitFromDB geeft het aantal toegestane hosts volgens de opgeslagen licentie en
// APP_LICENSE_PUBKEY; zonder geldige licentie 1.
func hostLimitFromDB(r *license.Repository) int {
	l, err := license.Active(context.Background(), r, os.Getenv("APP_LICENSE_PUBKEY"), time.Now())
	return license.HostLimit(l, err == nil)
}
