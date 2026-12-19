package cli

import (
	"os"
	"testing"
)

// TestHelpChangesNothingOnDisk: --help en -h schrijven geen toestand weg
// (geen host- of containerwijziging, geen bestanden in DATA_DIR of HOME).
func TestHelpChangesNothingOnDisk(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DATA_DIR", dir)
	t.Setenv("HOME", dir)
	for _, flag := range []string{"--help", "-h"} {
		code, _, errs := runHelpCLI(t, flag)
		if code != 0 || errs != "" {
			t.Fatalf("%s: code %d, stderr %q", flag, code, errs)
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 0 {
		t.Errorf("help heeft bestanden aangemaakt: %v (%v)", entries, err)
	}
}
