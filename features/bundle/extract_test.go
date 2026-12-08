package bundle

import (
	"bytes"
	"testing"
)

func TestReadArtifactsReturnsBytesPerKind(t *testing.T) {
	data, err := MakeBundle([]PackFile{
		{Soort: KindTemplate, Pad: "t.tar.zst", Data: []byte("tpl")},
		{Soort: KindCore, Pad: "core.tar.gz", Data: []byte("core-bytes")},
		{Soort: KindDBM, Pad: "yb.tar.gz", Data: []byte("dbm-bytes")},
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := ReadArtifacts(data)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got[KindCore], []byte("core-bytes")) || !bytes.Equal(got[KindDBM], []byte("dbm-bytes")) {
		t.Fatalf("verkeerde inhoud: %v", got)
	}
}

func TestReadArtifactsRefusesDamagedOrMissingKind(t *testing.T) {
	if _, err := ReadArtifacts([]byte("geen tar")); err == nil {
		t.Fatal("beschadigde bundel moet falen")
	}
	data, _ := MakeBundle([]PackFile{{Soort: KindCore, Pad: "c", Data: []byte("x")}})
	if _, err := ReadArtifacts(data); err == nil {
		t.Fatal("ontbrekende soort moet falen")
	}
}
