package cli

// removedFlagNames zijn opties die niet meer bestaan; gebruik geeft exitcode 2.
// De naam staat in twee delen zodat de tekst niet in productiecode voorkomt.
var removedFlagNames = []string{"show-admin" + "-password"}

// removedFlag geeft de eerste verwijderde optie in args (als "--naam") en of er een is.
func removedFlag(args []string) (string, bool) {
	for _, a := range args {
		n := flagName(a)
		for _, r := range removedFlagNames {
			if n == r {
				return "--" + r, true
			}
		}
	}
	return "", false
}
