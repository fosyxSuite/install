//go:build !windows

package cli

import "os"

// echoOff zet de echo van terminal f uit en geeft de functie die de oude stand herstelt.
func echoOff(f *os.File) (func(), error) {
	state, err := sttyRun(f, "-g")
	if err != nil {
		return nil, err
	}
	if _, err := sttyRun(f, "-echo"); err != nil {
		return nil, err
	}
	return func() { _, _ = sttyRun(f, state) }, nil
}
