package main

import (
	"bytes"
	"os"
	osexec "os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestHelpOfBuiltBinary(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "fosyx-installer")
	build := osexec.Command("go", "build", "-o", bin, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build mislukt: %v\n%s", err, out)
	}
	for _, flag := range []string{"--help", "-h"} {
		cmd := osexec.Command(bin, flag)
		devnull, err := os.Open(os.DevNull)
		if err != nil {
			t.Fatal(err)
		}
		defer devnull.Close()
		cmd.Stdin = devnull
		cmd.Env = append(os.Environ(), "DATA_DIR="+t.TempDir(), "HOME="+t.TempDir())
		var o, e bytes.Buffer
		cmd.Stdout, cmd.Stderr = &o, &e
		if err := cmd.Run(); err != nil || e.Len() != 0 {
			t.Fatalf("%s: %v stderr %q", flag, err, e.String())
		}
		n := len(regexp.MustCompile(`(?m)^ *\./fosyx-installer `).FindAllString(o.String(), -1))
		if n < 3 || !strings.Contains(o.String(), "--json") {
			t.Errorf("%s: te weinig voorbeeldregels (%d) of --json ontbreekt", flag, n)
		}
	}
}
