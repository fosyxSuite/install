package cli

import "testing"

func TestContainerSpecForDHCPHasNoIP(t *testing.T) {
	cfg := installConfig{Storage: "local-lvm", Bridge: "vmbr0", DHCP: true, IP: "10.0.0.5/24", Name: "fosyx"}
	lxc := buildLXCSpec(cfg)
	got := containerSpecFor(cfg, lxc)
	if got.Name != "fosyx" || got.Storage != "local-lvm" || got.Bridge != "vmbr0" || !got.DHCP || got.IP != "" || got.Gateway != "" {
		t.Errorf("got = %+v", got)
	}
	if got.MemoryMB != lxc.MemoryMB || got.Cores != lxc.Cores || got.DiskGB != lxc.DiskGB || got.Template != lxc.Template {
		t.Errorf("resources = %+v, lxc = %+v", got, lxc)
	}
}

func TestContainerSpecForStaticIPKeepsIP(t *testing.T) {
	cfg := installConfig{Storage: "data", Bridge: "vmbr1", IP: " 192.168.1.50/24 ", Name: "core"}
	got := containerSpecFor(cfg, buildLXCSpec(cfg))
	if got.DHCP || got.IP != "192.168.1.50/24" || got.Name != "core" || got.Storage != "data" {
		t.Errorf("got = %+v", got)
	}
}
