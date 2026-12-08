package hosts

import "testing"

// Hersteld: de test had een dns-FOUT in de invoer en eiste daarna dat HasError(out) false is;
// dat is tegenstrijdig. Dns is nu een waarschuwing, zodat alleen de internetfout wegvalt.
func TestSkipInternetOnlyChangesInternet(t *testing.T) {
	in := []PreflightCheck{
		{Name: PFDNS, Outcome: PreflightWarn, Message: "dns traag"},
		{Name: PFInternet, Outcome: PreflightError, Message: "geen route"},
	}
	out := SkipInternet(in)
	if out[0] != in[0] {
		t.Errorf("dns veranderd: %+v", out[0])
	}
	if out[1].Outcome != PreflightOK || out[1].Message != OfflineInternetMessage {
		t.Errorf("internet: %+v", out[1])
	}
	if in[1].Outcome != PreflightError {
		t.Error("invoer is aangepast")
	}
	if HasError(out) {
		t.Error("offline mag niet falen op internet")
	}
	withDNSError := SkipInternet([]PreflightCheck{
		{Name: PFDNS, Outcome: PreflightError, Message: "dns kapot"},
		{Name: PFInternet, Outcome: PreflightError, Message: "geen route"},
	})
	if !HasError(withDNSError) || withDNSError[0].Outcome != PreflightError {
		t.Error("een dns-fout moet blijven staan")
	}
}
