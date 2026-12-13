//go:build windows

package cli

import (
	"os"

	"golang.org/x/sys/windows"
)

// echoOff zet op Windows (geen stty) de echo uit via de consolestand en geeft de herstelfunctie.
func echoOff(f *os.File) (func(), error) {
	h := windows.Handle(f.Fd())
	var mode uint32
	if err := windows.GetConsoleMode(h, &mode); err != nil {
		return nil, err
	}
	if err := windows.SetConsoleMode(h, mode&^windows.ENABLE_ECHO_INPUT); err != nil {
		return nil, err
	}
	return func() { _ = windows.SetConsoleMode(h, mode) }, nil
}
