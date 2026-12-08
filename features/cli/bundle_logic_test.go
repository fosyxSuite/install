package cli

import (
	"reflect"
	"strings"
	"testing"

	"fosyxinstaller/features/bundle"
)

func TestParseOfflineArgs(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		want    offlineArgs
		rest    []string
		wantErr bool
	}{
		{"beide", []string{"--offline", "--bundle", "b.tar", "--dry-run"}, offlineArgs{true, "b.tar"}, []string{"--dry-run"}, false},
		{"gelijkteken", []string{"--bundle=b.tar", "--offline=true", "--config", "c"}, offlineArgs{true, "b.tar"}, []string{"--config", "c"}, false},
		{"offline-uit", []string{"--offline=false", "--bundle", "b.tar"}, offlineArgs{false, "b.tar"}, []string{}, false},
		{"zonder-bundle", []string{"--offline"}, offlineArgs{}, nil, true},
		{"bundle-zonder-waarde", []string{"--offline", "--bundle"}, offlineArgs{}, nil, true},
		{"bundle-waarde-is-vlag", []string{"--offline", "--bundle", "--yes"}, offlineArgs{}, nil, true},
		{"geen-offline", []string{"--yes"}, offlineArgs{}, []string{"--yes"}, false},
	}
	for _, c := range cases {
		got, rest, err := parseOfflineArgs(c.args)
		if (err != nil) != c.wantErr {
			t.Errorf("%s: fout %v", c.name, err)
			continue
		}
		if c.wantErr {
			continue
		}
		if got != c.want || !reflect.DeepEqual(append([]string{}, rest...), append([]string{}, c.rest...)) {
			t.Errorf("%s: got %+v rest %v", c.name, got, rest)
		}
	}
}

func testReport(ok bool) bundle.Report {
	return bundle.Report{OK: ok, Versie: 1, Items: []bundle.EntryResult{
		{Soort: "core", Pad: "core/core.tar", OK: true},
		{Soort: "dbm", Pad: "dbm/dbm.tar", OK: ok, Reden: "controlesom komt niet overeen"},
	}}
}

func TestFormatBundleReport(t *testing.T) {
	msg := bundleMessages("nl")
	good := formatBundleReport(testReport(true), msg)
	if !strings.Contains(good, "Bundel in orde: 2 bestanden") || !strings.HasSuffix(good, "\n") {
		t.Errorf("goed: %q", good)
	}
	bad := formatBundleReport(testReport(false), msg)
	if !strings.Contains(bad, msg["bundleBad"]) || !strings.Contains(bad, "FOUT") ||
		!strings.Contains(bad, "dbm/dbm.tar") || !strings.Contains(bad, "controlesom komt niet overeen") {
		t.Errorf("fout: %q", bad)
	}
	broken := formatBundleReport(bundle.Report{Fout: "manifest.json ontbreekt in de bundel"}, msg)
	if !strings.Contains(broken, "manifest.json ontbreekt") {
		t.Errorf("structuurfout: %q", broken)
	}
}

func TestFormatOfflineDryRunSaysNoInternet(t *testing.T) {
	msg := bundleMessages("nl")
	text := formatOfflineDryRun(testReport(true), "/tmp/b.tar", msg)
	for _, want := range []string{"geen internet nodig", "/tmp/b.tar", "core/core.tar", "dbm/dbm.tar"} {
		if !strings.Contains(text, want) {
			t.Errorf("mist %q in %q", want, text)
		}
	}
}

func TestHasConfigFlag(t *testing.T) {
	if !hasConfigFlag([]string{"--dry-run", "--config", "x"}) || !hasConfigFlag([]string{"--config=x"}) {
		t.Error("config niet herkend")
	}
	if hasConfigFlag([]string{"--dry-run", "config"}) || hasConfigFlag(nil) {
		t.Error("onterecht config herkend")
	}
}
