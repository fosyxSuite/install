//go:build linux

package cli

import (
	"os"

	"golang.org/x/sys/unix"
)

// ttyFile is waar als f een echte terminal is (isatty-ioctl TCGETS); /dev/null,
// pipes en gewone bestanden zijn dat niet.
func ttyFile(f *os.File) bool {
	_, err := unix.IoctlGetTermios(int(f.Fd()), unix.TCGETS)
	return err == nil
}
