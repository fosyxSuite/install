package adapters

import (
	"context"
	"net/netip"
	"testing"
)

type ipExecPM struct {
	ProxmoxClient
	out string
}

func (p ipExecPM) ExecInLXC(ctx context.Context, vmid int, cmd []string) (ExecResult, error) {
	return ExecResult{Stdout: p.out}, nil
}

func TestFakeCoreGivesIPv4(t *testing.T) {
	f, err := NewFakeCore("")
	if err != nil {
		t.Fatal(err)
	}
	ip, err := f.IPv4(context.Background())
	if a, perr := netip.ParseAddr(ip); err != nil || perr != nil || !a.Is4() {
		t.Fatalf("geen IPv4: %q %v %v", ip, err, perr)
	}
}

func TestRealCoreIPv4SkipsLoopbackAndIPv6(t *testing.T) {
	out := "1: lo    inet 127.0.0.1/8 scope host lo\n" +
		"2: eth0    inet6 fe80::1/64 scope link\n" +
		"2: eth0    inet 10.0.0.7/24 brd 10.0.0.255 scope global eth0\n"
	c := (&RealCore{PM: ipExecPM{out: out}}).WithVMID(120)
	ip, err := c.IPv4(context.Background())
	if err != nil || ip != "10.0.0.7" {
		t.Fatalf("ip=%q err=%v", ip, err)
	}
}

func TestRealCoreIPv4NoAddressIsError(t *testing.T) {
	c := (&RealCore{PM: ipExecPM{out: "2: eth0 inet6 fe80::1/64\n"}}).WithVMID(120)
	if ip, err := c.IPv4(context.Background()); err == nil {
		t.Fatalf("verwachtte een fout, kreeg %q", ip)
	}
}
