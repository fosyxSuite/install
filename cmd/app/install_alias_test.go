package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAutoInstallGezondheidFaaltAliasExitsOneAndRollsBack(t *testing.T) {
	env, dir, path := autoSetup(t, hostFile("pve", goodStorage, `[{"name":"vmbr0"}]`, ""))
	code, _, errs := exec(t, env, "--adapter", "fake", "--scenario", "gezondheid-faalt", "install", "--config", path, "--yes")
	if code != 1 || !strings.Contains(errs, "gezondheidscontrole") {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	data, _ := os.ReadFile(filepath.Join(dir, "fake-host.json"))
	if strings.Contains(string(data), "fosyx-core") {
		t.Errorf("container is niet opgeruimd:\n%s", data)
	}
}
