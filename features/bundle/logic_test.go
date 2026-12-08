package bundle

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func goodFiles() []PackFile {
	return []PackFile{
		{Soort: KindTemplate, Pad: "template/base.tar.zst", Data: []byte("TEMPLATE-DATA")},
		{Soort: KindCore, Pad: "core/core.tar", Data: []byte("CORE-DATA")},
		{Soort: KindDBM, Pad: "dbm/dbm.tar", Data: []byte("DBM-DATA")},
	}
}

func mustBundle(t *testing.T, files []PackFile) []byte {
	t.Helper()
	b, err := MakeBundle(files)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestVerifyGoodBundle(t *testing.T) {
	rep := VerifyBundle(bytes.NewReader(mustBundle(t, goodFiles())))
	if !rep.OK || rep.Fout != "" || rep.Versie != 1 || len(rep.Items) != 3 {
		t.Fatalf("rapport: %+v", rep)
	}
	for _, it := range rep.Items {
		if !it.OK {
			t.Errorf("item %s niet ok: %s", it.Pad, it.Reden)
		}
	}
}

func TestVerifyTamperedFileNamesThePath(t *testing.T) {
	data := bytes.Replace(mustBundle(t, goodFiles()), []byte("CORE-DATA"), []byte("CORE-DATX"), 1)
	rep := VerifyBundle(bytes.NewReader(data))
	if rep.OK {
		t.Fatal("beschadigde bundel mag niet ok zijn")
	}
	bad := 0
	for _, it := range rep.Items {
		if !it.OK {
			bad++
			if it.Pad != "core/core.tar" || it.Reden == "" {
				t.Errorf("verkeerd item: %+v", it)
			}
		}
	}
	if bad != 1 {
		t.Errorf("verwacht 1 fout, kreeg %d", bad)
	}
}

func TestVerifyTruncatedAndGarbageGiveFoutNotPanic(t *testing.T) {
	good := mustBundle(t, goodFiles())
	for name, data := range map[string][]byte{
		"afgekapt": good[:len(good)/3],
		"rommel":   []byte(strings.Repeat("niet een tar ", 100)),
		"leeg":     {},
	} {
		rep := VerifyBundle(bytes.NewReader(data))
		if rep.OK || rep.Fout == "" {
			t.Errorf("%s: %+v", name, rep)
		}
	}
}

func TestVerifyWithoutManifest(t *testing.T) {
	_, _, err := ScanTar(bytes.NewReader(mustBundleNoManifest(t)))
	if !errors.Is(err, ErrNoManifest) {
		t.Fatalf("verwacht ErrNoManifest, kreeg %v", err)
	}
}

func mustBundleNoManifest(t *testing.T) []byte {
	t.Helper()
	full := mustBundle(t, goodFiles())
	// zelfde tar zonder het manifest: bouw opnieuw met alleen de bestanden zonder manifest
	m := bytes.Replace(full, []byte(ManifestName), []byte("andere.json"), 1)
	return m
}

func TestScanTarSums(t *testing.T) {
	_, sums, err := ScanTar(bytes.NewReader(mustBundle(t, goodFiles())))
	if err != nil {
		t.Fatal(err)
	}
	if got := sums["core/core.tar"]; got.Grootte != 9 || len(got.SHA256) != 64 {
		t.Errorf("som: %+v", got)
	}
	if _, ok := sums[ManifestName]; ok {
		t.Error("manifest hoort niet in de sommen")
	}
}

func TestCompareEntries(t *testing.T) {
	m := Manifest{Versie: 1, Bestanden: []Entry{
		{Soort: KindCore, Pad: "a", SHA256: "x", Grootte: 1},
		{Soort: KindDBM, Pad: "b", SHA256: "y", Grootte: 2},
		{Soort: KindTemplate, Pad: "c", SHA256: "z", Grootte: 3},
		{Soort: KindTemplate, Pad: "d", SHA256: "q", Grootte: 4},
	}}
	sums := map[string]FileSum{
		"a": {SHA256: "x", Grootte: 1},
		"b": {SHA256: "ANDERS", Grootte: 2},
		"c": {SHA256: "z", Grootte: 99},
	}
	res := CompareEntries(m, sums)
	want := []struct {
		ok    bool
		reden string
	}{{true, ""}, {false, "controlesom"}, {false, "grootte"}, {false, "ontbreekt"}}
	if len(res) != 4 {
		t.Fatalf("aantal: %d", len(res))
	}
	for i, w := range want {
		if res[i].OK != w.ok || !strings.Contains(res[i].Reden, w.reden) {
			t.Errorf("regel %d: %+v", i, res[i])
		}
	}
}

func TestValidateManifest(t *testing.T) {
	sha := strings.Repeat("a", 64)
	ok := func() Manifest {
		return Manifest{Versie: 1, Bestanden: []Entry{
			{Soort: KindTemplate, Pad: "t", SHA256: sha},
			{Soort: KindCore, Pad: "c", SHA256: sha},
			{Soort: KindDBM, Pad: "d", SHA256: sha},
		}}
	}
	if err := ValidateManifest(ok()); err != nil {
		t.Fatalf("geldig manifest: %v", err)
	}
	cases := map[string]func(*Manifest){
		"versie":       func(m *Manifest) { m.Versie = 2 },
		"soort-mist":   func(m *Manifest) { m.Bestanden = m.Bestanden[:2] },
		"soort-onbek":  func(m *Manifest) { m.Bestanden[0].Soort = "iets" },
		"pad-omhoog":   func(m *Manifest) { m.Bestanden[0].Pad = "../x" },
		"pad-absoluut": func(m *Manifest) { m.Bestanden[0].Pad = "/etc/x" },
		"pad-dubbel":   func(m *Manifest) { m.Bestanden[1].Pad = "t" },
		"pad-manifest": func(m *Manifest) { m.Bestanden[0].Pad = ManifestName },
		"sha-kort":     func(m *Manifest) { m.Bestanden[0].SHA256 = "abc" },
		"sha-hoofd":    func(m *Manifest) { m.Bestanden[0].SHA256 = strings.Repeat("A", 64) },
		"grootte":      func(m *Manifest) { m.Bestanden[0].Grootte = -1 },
	}
	for name, mutate := range cases {
		m := ok()
		mutate(&m)
		if err := ValidateManifest(m); err == nil {
			t.Errorf("%s: verwacht een fout", name)
		}
	}
}

func TestParseManifest(t *testing.T) {
	if _, err := ParseManifest([]byte(`{"versie":1,"bestanden":[]}`)); err != nil {
		t.Errorf("geldig: %v", err)
	}
	for _, bad := range []string{``, `nope`, `{"versie":1,"onbekend":2}`, `{"versie":1} {"x":1}`} {
		if _, err := ParseManifest([]byte(bad)); err == nil {
			t.Errorf("%q: verwacht een fout", bad)
		}
	}
}
