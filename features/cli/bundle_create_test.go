package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func artefacts(t *testing.T) (dir, tpl, core, dbm string) {
	t.Helper()
	dir = t.TempDir()
	tpl, core, dbm = filepath.Join(dir, "sjabloon.tar.zst"), filepath.Join(dir, "core.tar"), filepath.Join(dir, "dbm.tar")
	for p, d := range map[string]string{tpl: "T-DATA", core: "C-DATA", dbm: "D-DATA"} {
		if err := os.WriteFile(p, []byte(d), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return
}

func TestParseBundleCreateArgs(t *testing.T) {
	a, err := parseBundleCreateArgs([]string{"--template", "a", "--core=b", "--dbm", "c", "--out", "d"})
	if err != nil || a != (createArgs{Template: "a", Core: "b", DBM: "c", Out: "d"}) {
		t.Fatalf("%+v %v", a, err)
	}
	bad := [][]string{
		{}, {"--template", "a", "--core", "b", "--dbm", "c"},
		{"--template", "a", "--core", "b", "--out", "d"},
		{"--template", "a", "--core", "b", "--dbm", "c", "--out", "d", "extra"},
		{"--template", "a", "--core", "b", "--dbm", "c", "--out", "d", "--onbekend"},
		{"--template", "", "--core", "b", "--dbm", "c", "--out", "d"},
	}
	for _, args := range bad {
		if _, err := parseBundleCreateArgs(args); err == nil {
			t.Errorf("verwacht fout voor %v", args)
		}
	}
}

func TestReadPackFiles(t *testing.T) {
	dir, tpl, core, dbm := artefacts(t)
	files, bad, err := readPackFiles(createArgs{Template: tpl, Core: core, DBM: dbm, Out: "x"})
	if err != nil || bad != "" || len(files) != 3 {
		t.Fatalf("%v %q %v", files, bad, err)
	}
	if files[0].Soort != "template" || files[0].Pad != "template/sjabloon.tar.zst" || string(files[0].Data) != "T-DATA" ||
		files[1].Pad != "core/core.tar" || files[2].Soort != "dbm" || files[2].Pad != "dbm/dbm.tar" {
		t.Errorf("onverwacht: %+v", files)
	}
	missing := filepath.Join(dir, "weg.tar")
	if _, bad, err := readPackFiles(createArgs{Template: tpl, Core: missing, DBM: dbm}); err == nil || bad != missing {
		t.Errorf("bad %q err %v", bad, err)
	}
}

func TestBundleCreateThenVerifyAndOffline(t *testing.T) {
	dir, tpl, core, dbm := artefacts(t)
	out := filepath.Join(dir, "bundel.tar")
	code, stdout, errOut := runBundleCLI(t, "bundle", "create", "--template", tpl, "--core", core, "--dbm", dbm, "--out", out)
	if code != 0 || errOut != "" || !strings.Contains(stdout, "bundel.tar") {
		t.Fatalf("create: %d %q %q", code, stdout, errOut)
	}
	code, stdout, _ = runBundleCLI(t, "bundle", "verify", out)
	if code != 0 || !strings.Contains(stdout, "Bundel in orde: 3 bestanden gecontroleerd.") || strings.Count(stdout, "ok") < 3 {
		t.Fatalf("verify: %d %q", code, stdout)
	}
	code, stdout, errOut = runBundleCLI(t, "install", "--offline", "--bundle", out, "--dry-run")
	if code != 0 || !strings.Contains(stdout, "geen internet nodig") || errOut != "" {
		t.Fatalf("offline: %d %q %q", code, stdout, errOut)
	}
	code, stdout, _ = runBundleCLI(t, "--json", "install", "--offline", "--bundle", out, "--dry-run")
	if code != 0 || !strings.Contains(stdout, `"offline": true`) && !strings.Contains(stdout, `"offline":true`) {
		t.Fatalf("offline json: %d %q", code, stdout)
	}
}

func TestBundleCreateDamagedIsRefused(t *testing.T) {
	dir, tpl, core, dbm := artefacts(t)
	out := filepath.Join(dir, "bundel.tar")
	runBundleCLI(t, "bundle", "create", "--template", tpl, "--core", core, "--dbm", dbm, "--out", out)
	data, _ := os.ReadFile(out)
	data = []byte(strings.Replace(string(data), "D-DATA", "D-DATX", 1))
	os.WriteFile(out, data, 0o600)
	code, stdout, errOut := runBundleCLI(t, "bundle", "verify", out)
	if code != 1 || !strings.Contains(stdout, "FOUT") || !strings.Contains(errOut, "beschadigd of onvolledig") {
		t.Fatalf("verify: %d %q %q", code, stdout, errOut)
	}
	code, _, errOut = runBundleCLI(t, "install", "--offline", "--bundle", out, "--dry-run")
	if code != 1 || !strings.Contains(errOut, "Offline installatie geweigerd: bundel "+out+" is beschadigd of onvolledig.") {
		t.Fatalf("install: %d %q", code, errOut)
	}
}

func TestBundleCreateMissingFlagIsExit2AndWritesNothing(t *testing.T) {
	dir, tpl, core, _ := artefacts(t)
	out := filepath.Join(dir, "bundel.tar")
	code, _, errOut := runBundleCLI(t, "bundle", "create", "--template", tpl, "--core", core, "--out", out)
	if code != 2 || !strings.Contains(errOut, "Gebruik: app bundle create") {
		t.Fatalf("%d %q", code, errOut)
	}
	if _, err := os.Stat(out); err == nil {
		t.Error("bundel mag niet bestaan")
	}
}

func TestBundleCreateMissingFileIsExit1AndWritesNothing(t *testing.T) {
	dir, tpl, core, _ := artefacts(t)
	out := filepath.Join(dir, "bundel.tar")
	weg := filepath.Join(dir, "weg.tar")
	code, _, errOut := runBundleCLI(t, "bundle", "create", "--template", tpl, "--core", core, "--dbm", weg, "--out", out)
	if code != 1 || !strings.Contains(errOut, weg) {
		t.Fatalf("%d %q", code, errOut)
	}
	if _, err := os.Stat(out); err == nil {
		t.Error("bundel mag niet bestaan")
	}
}

func TestBundleWithoutSubcommandShowsUsage(t *testing.T) {
	code, _, errOut := runBundleCLI(t, "bundle")
	if code != 2 || !strings.Contains(errOut, "bundle create") || !strings.Contains(errOut, "bundle verify") {
		t.Fatalf("zonder: %d %q", code, errOut)
	}
	code, stdout, _ := runBundleCLI(t, "bundle", "--help")
	if code != 0 || !strings.Contains(stdout, "bundle create") || !strings.Contains(stdout, "bundle verify") ||
		!strings.Contains(stdout, "bundel.tar") {
		t.Fatalf("--help: %d %q", code, stdout)
	}
}

func TestHelpListsBundleCreateAndVerify(t *testing.T) {
	_, out, _ := runBundleCLI(t, "help")
	if !strings.Contains(out, "bundle create") || !strings.Contains(out, "bundle verify") {
		t.Errorf("help: %q", out)
	}
}
