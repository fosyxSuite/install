package cli

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestHelpShortAndLongAreIdenticalAndCreateNoFiles(t *testing.T) {
	data, home := t.TempDir(), t.TempDir()
	t.Setenv("DATA_DIR", data)
	t.Setenv("HOME", home)
	_, long, _ := runHelpCLI(t, "--help")
	_, short, _ := runHelpCLI(t, "-h")
	if long == "" || long != short {
		t.Fatalf("--help en -h verschillen")
	}
	for _, d := range []string{data, home} {
		entries, err := os.ReadDir(d)
		if err != nil || len(entries) != 0 {
			t.Errorf("%s bevat bestanden na --help: %v %v", d, entries, err)
		}
	}
}

func TestHelpHasExampleLinesJSONAndExitCodes(t *testing.T) {
	_, out, _ := runHelpCLI(t, "--help")
	ex := regexp.MustCompile(`(?m)^ *\./fosyx-installer `)
	if n := len(ex.FindAllString(out, -1)); n < 3 {
		t.Errorf("voorbeeldregels: %d", n)
	}
	for _, want := range []string{
		"install --config install.json --yes", "install --config install.json --yes --json",
		"./fosyx-installer status", "nooit in uitvoer",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("help mist %q", want)
		}
	}
	for _, code := range []string{"0", "1", "2"} {
		if !regexp.MustCompile(`(?m)^ *` + code + ` `).MatchString(out) {
			t.Errorf("exitcode %s ontbreekt", code)
		}
	}
}
