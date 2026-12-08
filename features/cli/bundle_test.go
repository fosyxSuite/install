package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fosyxinstaller/features/bundle"
)

func writeBundle(t *testing.T, corrupt bool) string {
	t.Helper()
	data, err := bundle.MakeBundle([]bundle.PackFile{
		{Soort: bundle.KindTemplate, Pad: "template/base.tar.zst", Data: []byte("TEMPLATE-DATA")},
		{Soort: bundle.KindCore, Pad: "core/core.tar", Data: []byte("CORE-DATA")},
		{Soort: bundle.KindDBM, Pad: "dbm/dbm.tar", Data: []byte("DBM-DATA")},
	})
	if err != nil {
		t.Fatal(err)
	}
	if corrupt {
		data = bytes.Replace(data, []byte("DBM-DATA"), []byte("DBM-DATX"), 1)
	}
	path := filepath.Join(t.TempDir(), "bundel.tar")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func runBundleCLI(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	t.Setenv("APP_LANG", "nl")
	var stdout, stderr bytes.Buffer
	code := RunWithInput(args, strings.NewReader(""), &stdout, &stderr, "test")
	return code, stdout.String(), stderr.String()
}

func TestBundleVerifyGoodIsExit0(t *testing.T) {
	code, out, errOut := runBundleCLI(t, "bundle", "verify", writeBundle(t, false))
	if code != 0 || !strings.Contains(out, "Bundel in orde") || errOut != "" {
		t.Fatalf("code %d out %q err %q", code, out, errOut)
	}
}

func TestBundleVerifyJSON(t *testing.T) {
	code, out, _ := runBundleCLI(t, "--json", "bundle", "verify", writeBundle(t, false))
	var rep bundle.Report
	if code != 0 || json.Unmarshal([]byte(out), &rep) != nil || !rep.OK || len(rep.Items) != 3 {
		t.Fatalf("code %d out %q", code, out)
	}
}

func TestBundleVerifyCorruptIsExit1(t *testing.T) {
	code, out, errOut := runBundleCLI(t, "bundle", "verify", writeBundle(t, true))
	if code != 1 || !strings.Contains(out, "dbm/dbm.tar") || errOut == "" {
		t.Fatalf("code %d out %q err %q", code, out, errOut)
	}
}

func TestBundleVerifyUsageAndMissingFile(t *testing.T) {
	if code, _, errOut := runBundleCLI(t, "bundle", "verify"); code != 2 || errOut == "" {
		t.Errorf("zonder pad: %d %q", code, errOut)
	}
	if code, _, errOut := runBundleCLI(t, "bundle", "verify", filepath.Join(t.TempDir(), "weg.tar")); code != 1 || errOut == "" {
		t.Errorf("ontbrekend bestand: %d %q", code, errOut)
	}
}

func TestOfflineDryRunNeedsNoInternet(t *testing.T) {
	code, out, errOut := runBundleCLI(t, "install", "--offline", "--bundle", writeBundle(t, false), "--dry-run")
	if code != 0 || !strings.Contains(out, "geen internet nodig") || errOut != "" {
		t.Fatalf("code %d out %q err %q", code, out, errOut)
	}
}

func TestOfflineInstallRefusesCorruptBundle(t *testing.T) {
	code, out, errOut := runBundleCLI(t, "install", "--offline", "--bundle", writeBundle(t, true), "--dry-run")
	if code != 1 || out != "" || !strings.Contains(errOut, "geweigerd") {
		t.Fatalf("code %d out %q err %q", code, out, errOut)
	}
	code, _, errOut = runBundleCLI(t, "install", "--offline", "--bundle", writeBundle(t, true), "--config", "x.json", "--yes")
	if code != 1 || !strings.Contains(errOut, "geweigerd") {
		t.Fatalf("zonder dry-run: code %d err %q", code, errOut)
	}
}

func TestOfflineWithoutBundleIsUsageError(t *testing.T) {
	code, _, errOut := runBundleCLI(t, "install", "--offline", "--dry-run")
	if code != 2 || !strings.Contains(errOut, "--bundle") {
		t.Fatalf("code %d err %q", code, errOut)
	}
}

func TestHelpListsBundleVerify(t *testing.T) {
	_, out, _ := runBundleCLI(t, "help")
	if !strings.Contains(out, "bundle verify") || !strings.Contains(out, "--offline --bundle") {
		t.Errorf("help mist bundle: %q", out)
	}
}
