package pvelocal

import (
	"strings"
	"testing"
)

func TestIsDebian13(t *testing.T) {
	cases := []struct {
		name, in string
		want     bool
	}{
		{"trixie", "PRETTY_NAME=\"Debian GNU/Linux 13 (trixie)\"\nID=debian\nVERSION_ID=\"13\"\nVERSION_CODENAME=trixie\n", true},
		{"alleen codename", "ID=debian\nVERSION_CODENAME=trixie\n", true},
		{"debian 12", "ID=debian\nVERSION_ID=\"12\"\nVERSION_CODENAME=bookworm\n", false},
		{"ubuntu", "ID=ubuntu\nVERSION_ID=\"24.04\"\n", false},
		{"leeg", "", false},
	}
	for _, c := range cases {
		if got := IsDebian13(c.in); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

func TestHostsNeedFix(t *testing.T) {
	cases := map[string]bool{
		"": true, "\n": true, "127.0.1.1": true, "127.0.0.1 127.0.1.1": true,
		"192.168.1.10": false, "127.0.1.1 192.168.1.10": false,
	}
	for in, want := range cases {
		if got := HostsNeedFix(in); got != want {
			t.Errorf("%q: %v, want %v", in, got, want)
		}
	}
}

func TestFixHostsReplacesLoopbackNameAndIsIdempotent(t *testing.T) {
	cur := "127.0.0.1 localhost\n127.0.1.1 pve1\n::1 localhost ip6-localhost\n"
	want := "127.0.0.1 localhost\n::1 localhost ip6-localhost\n192.168.1.10 pve1\n"
	got := FixHosts(cur, "pve1", "192.168.1.10")
	if got != want {
		t.Fatalf("got %q", got)
	}
	if again := FixHosts(got, "pve1", "192.168.1.10"); again != got {
		t.Fatalf("niet idempotent: %q", again)
	}
}

func TestFixHostsFQDNGetsShortAlias(t *testing.T) {
	got := FixHosts("127.0.0.1 localhost\n", "pve1.example.org", "10.0.0.5")
	if !strings.Contains(got, "10.0.0.5 pve1.example.org pve1\n") {
		t.Fatalf("got %q", got)
	}
}

func TestParsePrimary(t *testing.T) {
	route := "1.1.1.1 via 192.168.1.1 dev eth0 src 192.168.1.10 uid 0\n    cache\n"
	addr := "2: eth0    inet 192.168.1.10/24 brd 192.168.1.255 scope global eth0\n"
	n, err := ParsePrimary(route, addr)
	want := PrimaryNet{Iface: "eth0", IP: "192.168.1.10", CIDR: "192.168.1.10/24", Gateway: "192.168.1.1"}
	if err != nil || n != want {
		t.Fatalf("got %+v %v", n, err)
	}
	if _, err := ParsePrimary("unreachable", addr); err == nil {
		t.Fatal("verwacht een fout zonder dev/src")
	}
}

func TestBuildInterfacesBridgesPrimaryNIC(t *testing.T) {
	got := BuildInterfaces(PrimaryNet{Iface: "eth0", IP: "192.168.1.10", CIDR: "192.168.1.10/24", Gateway: "192.168.1.1"})
	for _, want := range []string{"iface eth0 inet manual\n", "auto vmbr0\n", "iface vmbr0 inet static\n",
		"        address 192.168.1.10/24\n", "        gateway 192.168.1.1\n", "        bridge-ports eth0\n", "        bridge-fd 0\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("mist %q in %q", want, got)
		}
	}
	if strings.Contains(BuildInterfaces(PrimaryNet{Iface: "eth0", CIDR: "10.0.0.2/24"}), "gateway") {
		t.Error("geen gateway verwacht")
	}
}

func TestKeyringChecksumAndSources(t *testing.T) {
	if err := VerifyKeyring([]byte("niet de sleutel")); err == nil {
		t.Fatal("verkeerde sha256 moet falen")
	}
	s := SourcesFile()
	for _, want := range []string{"Types: deb", "URIs: http://download.proxmox.com/debian/pve", "Suites: trixie",
		"Components: pve-no-subscription", "Signed-By: /usr/share/keyrings/proxmox-archive-keyring.gpg"} {
		if !strings.Contains(s, want) {
			t.Errorf("mist %q", want)
		}
	}
}

func TestResumeUnitRunsResumeCommand(t *testing.T) {
	u := ResumeUnit("/root/fosyx-installer")
	if !strings.Contains(u, "ExecStart=/root/fosyx-installer proxmox install --resume") || !strings.Contains(u, "Type=oneshot") {
		t.Fatalf("unit: %q", u)
	}
}
