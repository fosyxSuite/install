package cli

import (
	"net/netip"
	"strings"

	"fosyxinstaller/features/installer"
)

// coreNotes is de tekst na een geslaagde stap 'core': de andere modules (FosyxLog,
// FosyxData, FosyxDBM, FosyxERP, enz.) installeert de gebruiker vanuit Fosyx Core.
func coreNotes(msg messages) string {
	if isEnglish(msg) {
		return "Log in at the URL above. You can install the other modules (FosyxLog, FosyxData, FosyxDBM, FosyxERP, etc.) from within Fosyx Core."
	}
	return "Log in op de URL hierboven. De andere modules (FosyxLog, FosyxData, FosyxDBM, FosyxERP, enz.) installeert u vanuit Fosyx Core."
}

// hasCoreStep is waar als res een geslaagde stap 'core' bevat (done of already_done).
func hasCoreStep(res installer.RunResult) bool {
	for _, s := range res.Steps {
		if s.Name == installer.StepCore && (s.Status == installer.StatusDone || s.Status == installer.StatusAlreadyDone) {
			return true
		}
	}
	return false
}

// hostForURL geeft het hostdeel van de URL voor een IP-adres: IPv6 tussen haken, een
// eventuele /prefix weggelaten. Geen geldig IP: "" en ok=false.
func hostForURL(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if i := strings.Index(s, "/"); i >= 0 {
		s = s[:i]
	}
	addr, err := netip.ParseAddr(s)
	if err != nil {
		return "", false
	}
	if addr.Is6() {
		return "[" + addr.String() + "]", true
	}
	return addr.String(), true
}
