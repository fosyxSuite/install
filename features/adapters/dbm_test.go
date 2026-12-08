package adapters

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestFakeDBMReadyIsDefault(t *testing.T) {
	for _, sc := range []string{"", "klaar"} {
		d, err := NewFakeDBM(sc)
		if err != nil {
			t.Fatal(err)
		}
		if err := d.InstallYugabyte(context.Background(), DBMSpec{Container: "core"}); err != nil {
			t.Fatal(err)
		}
		if err := d.WaitReady(context.Background(), time.Second); err != nil {
			t.Fatalf("scenario %q: %v", sc, err)
		}
	}
}

func TestFakeDBMNeverReadyTimesOut(t *testing.T) {
	d, _ := NewFakeDBM("nooit-klaar")
	err := d.WaitReady(context.Background(), 20*time.Millisecond)
	if err == nil || !strings.Contains(err.Error(), "time-out") {
		t.Fatalf("fout = %v", err)
	}
}

func TestFakeDBMInstallFailedAndUnknown(t *testing.T) {
	d, _ := NewFakeDBM("installatie-mislukt")
	spec := DBMSpec{Container: "core", Password: "geheim-123"}
	err := d.InstallYugabyte(context.Background(), spec)
	if err == nil || strings.Contains(err.Error(), "geheim-123") {
		t.Fatalf("fout = %v", err)
	}
	if _, err := NewFakeDBM("rommel"); err == nil {
		t.Fatal("onbekend scenario moet falen")
	}
}

func TestDBMSpecNeverShowsPassword(t *testing.T) {
	spec := DBMSpec{Container: "core", Password: "geheim-123"}
	for _, s := range []string{spec.String(), fmt.Sprintf("%v %+v %#v %s", spec, spec, spec, &spec)} {
		if strings.Contains(s, "geheim-123") {
			t.Fatalf("wachtwoord gelekt: %s", s)
		}
	}
	if !strings.Contains(spec.String(), "core") {
		t.Fatal("containernaam ontbreekt")
	}
}
