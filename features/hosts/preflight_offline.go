package hosts

// OfflineInternetMessage is de toelichting bij de overgeslagen internetcontrole.
const OfflineInternetMessage = "overgeslagen (offline installatie)"

// SkipInternet geeft een kopie van checks waarin de controle PFInternet altijd ok is met
// OfflineInternetMessage; de andere controles blijven ongewijzigd. checks zelf verandert niet.
func SkipInternet(checks []PreflightCheck) []PreflightCheck {
	out := make([]PreflightCheck, len(checks))
	copy(out, checks)
	for i := range out {
		if out[i].Name == PFInternet {
			out[i].Outcome = PreflightOK
			out[i].Message = OfflineInternetMessage
		}
	}
	return out
}
