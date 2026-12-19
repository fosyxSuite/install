package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Rechtgezet: de verificatie van --help bouwt ./fosyx-installer in de reporoot (staat in .gitignore); dat gebouwde bestand is geen broncode en wordt overgeslagen.
func TestRemovedFlagTextOnlyInTests(t *testing.T) {
	needle := "show-admin" + "-password"
	root := filepath.Join("..", "..")
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" || d.Name() == "node_modules" {
				return fs.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(p, "_test.go") {
			return nil
		}
		if filepath.Dir(p) == root && (d.Name() == "fosyx-installer" || d.Name() == "fosyx-installer.exe") {
			return nil
		}
		data, rerr := os.ReadFile(p)
		if rerr == nil && strings.Contains(string(data), needle) {
			t.Errorf("%s noemt de verwijderde optie", p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
