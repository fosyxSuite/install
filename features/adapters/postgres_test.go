package adapters

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"
	"time"
)

func TestFakePostgresLifecycle(t *testing.T) {
	ctx := context.Background()
	f := NewFakePostgres()
	spec := PostgresSpec{Name: "core-db", VMID: 150, Template: CoreDBTemplate}
	if err := f.Create(ctx, spec); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(CoreDBTemplate, "debian-13") {
		t.Fatal("template")
	}
	ok, id, _ := f.Exists(ctx, "core-db")
	if !ok || id != 150 {
		t.Fatalf("exists %v %d", ok, id)
	}
	if f.Containers["core-db"].Template != CoreDBTemplate {
		t.Fatal("template niet vastgelegd")
	}
	ip, err := f.Address(ctx, 150)
	if err != nil || ip != "10.0.0.52" || net.ParseIP(ip).To4() == nil {
		t.Fatalf("ip %q %v", ip, err)
	}
	if err := f.Delete(ctx, 150); err != nil {
		t.Fatal(err)
	}
	if ok, _, _ := f.Exists(ctx, "core-db"); ok {
		t.Fatal("nog aanwezig")
	}
}

func TestFakePostgresInstallRecordsAndHidesPassword(t *testing.T) {
	ctx := context.Background()
	f := NewFakePostgres()
	_ = f.Create(ctx, PostgresSpec{VMID: 150})
	if err := f.Install(ctx, 150, "Geheim123!", "10.0.0.0/24"); err != nil {
		t.Fatal(err)
	}
	if len(f.Executed()) == 0 {
		t.Fatal("geen commando's")
	}
	f.InstallErr = errors.New("mislukt met Geheim123! erin")
	err := f.Install(ctx, 150, "Geheim123!", "10.0.0.0/24")
	if err == nil || strings.Contains(err.Error(), "Geheim123!") {
		t.Fatalf("fout %v", err)
	}
}

func TestFakePostgresWaitReady(t *testing.T) {
	ctx := context.Background()
	f := NewFakePostgres()
	if err := f.WaitReady(ctx, 1, time.Second); err != nil {
		t.Fatal(err)
	}
	f.WaitErr = errors.New("niet klaar")
	if err := f.WaitReady(ctx, 1, time.Second); err == nil {
		t.Fatal("verwachtte fout")
	}
}
