package adapters

import (
	"context"
	"errors"
	"testing"
)

func TestFakeSystemInfoDefaultIsGood(t *testing.T) {
	info, err := NewFakeProxmox(Scenario{}).SystemInfo(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if info.CPUCores < 2 || info.MemoryMB < 4096 || info.DiskFreeGB < 20 ||
		!info.NetworkOK || !info.DNSOK || !info.InternetOK || info.ClockSkewSeconds != 0 || info.DNSName == "" {
		t.Fatalf("unexpected %+v", info)
	}
	if info.CPUErr != nil || info.MemoryErr != nil || info.DiskErr != nil || info.NetworkErr != nil ||
		info.ClockErr != nil || info.DNSErr != nil || info.InternetErr != nil {
		t.Fatalf("errors set: %+v", info)
	}
}

func TestFakeSystemInfoMemoryAndClockAreConfigurable(t *testing.T) {
	f := NewFakeProxmox(Scenario{})
	in := DefaultFakeSystemInfo()
	in.MemoryMB = 2048
	in.ClockSkewSeconds = 90
	f.SetSystemInfo(in)
	info, _ := f.SystemInfo(context.Background())
	if info.MemoryMB != 2048 || info.ClockSkewSeconds != 90 || info.CPUCores != 4 {
		t.Fatalf("unexpected %+v", info)
	}
}

func TestFakeSystemInfoDNSErrorBlocksOnlyDNS(t *testing.T) {
	in := DefaultFakeSystemInfo()
	in.DNSOK = false
	in.DNSErr = errors.New("lookup failed")
	f := NewFakeProxmox(Scenario{System: &in})
	info, err := f.SystemInfo(context.Background())
	if err != nil || info.DNSErr == nil {
		t.Fatalf("want dns error only: %v %+v", err, info)
	}
	if info.CPUErr != nil || info.MemoryErr != nil || info.DiskErr != nil || info.NetworkErr != nil ||
		info.ClockErr != nil || info.InternetErr != nil || info.MemoryMB != 8192 || !info.InternetOK {
		t.Fatalf("other measurements affected: %+v", info)
	}
}

func TestRealSystemInfoIsNotImplementedWithoutPanic(t *testing.T) {
	_, err := NewRealProxmox("https://x:8006", "pve", "a@pam!b", "s", "", nil).SystemInfo(context.Background())
	if !errors.Is(err, ErrNotImplemented) || err.Error() != "niet geïmplementeerd" {
		t.Fatalf("got %v", err)
	}
}
