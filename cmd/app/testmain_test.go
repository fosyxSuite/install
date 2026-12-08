package main

import (
	"os"
	"testing"
)

// De bestaande hervat-tests draaien `app install` zonder --config; dat vervolgt bewust.
func TestMain(m *testing.M) {
	os.Setenv("FOSYX_INSTALL_RESUME", "1")
	os.Exit(m.Run())
}
