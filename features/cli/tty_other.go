//go:build !linux && !darwin && !freebsd && !netbsd && !openbsd && !dragonfly && !windows

package cli

import "os"

// ttyFile: op overige platformen is stdin nooit een terminal (veilig: er wordt niet gevraagd).
func ttyFile(f *os.File) bool { return false }
