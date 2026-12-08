package main

import (
	"os"
	"strings"
	"testing"
)

func TestMakefileBuildsSixStaticBinariesWithVersion(t *testing.T) {
	data, err := os.ReadFile("Makefile")
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, want := range []string{
		"linux-amd64", "linux-arm64", "darwin-amd64", "darwin-arm64",
		"windows-amd64", "windows-arm64",
		"CGO_ENABLED=0", "-X main.version=$(VERSION)", "build-all:",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("Makefile mist %q", want)
		}
	}
}
