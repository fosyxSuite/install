//go:build windows

package cli

import (
	"os"

	"golang.org/x/sys/windows"
)

// ttyFile is waar als f een console is (GetConsoleMode lukt).
func ttyFile(f *os.File) bool {
	var mode uint32
	return windows.GetConsoleMode(windows.Handle(f.Fd()), &mode) == nil
}
