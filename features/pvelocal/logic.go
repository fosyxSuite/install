package pvelocal

import (
	"fmt"
	"strings"
)

// IsDebian13 geeft true als de tekst van /etc/os-release Debian 13 (trixie) beschrijft:
// ID=debian (aanhalingstekens toegestaan) en VERSION_ID 13 of 13.x, of VERSION_CODENAME=trixie.
// Ubuntu, Debian 12 en lege tekst geven false. Negeer commentaarregels.
func IsDebian13(osRelease string) bool {
	kv := map[string]string{}
	for _, line := range strings.Split(osRelease, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		kv[strings.TrimSpace(k)] = strings.Trim(strings.TrimSpace(v), "\"'")
	}
	if kv["ID"] != "debian" {
		return false
	}
	v := kv["VERSION_ID"]
	return v == "13" || strings.HasPrefix(v, "13.") || kv["VERSION_CODENAME"] == "trixie"
}

// HostsNeedFix beoordeelt de uitvoer van `hostname --ip-address`: true als die (na trimmen)
// leeg is of ALLE adressen beginnen met "127." (dus ook 127.0.1.1). Meerdere adressen staan
// gescheiden door spaties; zodra één adres niet met 127. begint, is false het antwoord.
func HostsNeedFix(ipOut string) bool {
	for _, a := range strings.Fields(ipOut) {
		if !strings.HasPrefix(a, "127.") {
			return false
		}
	}
	return true
}

// FixHosts geeft de nieuwe inhoud van /etc/hosts: verwijder elke regel (niet-commentaar) die
// de hostnaam als naam of alias bevat of begint met "127.0.1.1", voeg daarna één regel toe
// "<ip> <hostnaam>" (een spatie), laat alle andere regels (localhost, ::1, commentaar) ongemoeid
// in dezelfde volgorde, en eindig met een newline. Is de gewenste regel er al exact, dan
// blijft de inhoud gelijk (idempotent). Een hostnaam met punt (fqdn.example) komt als
// "<ip> <fqdn> <korte naam>" in de regel.
func FixHosts(current, hostname, ip string) string {
	short, _, _ := strings.Cut(hostname, ".")
	var out []string
	for _, line := range strings.Split(current, "\n") {
		t := strings.TrimSpace(line)
		if t == "" {
			continue
		}
		if strings.HasPrefix(t, "#") {
			out = append(out, line)
			continue
		}
		if hostsLineDrops(t, hostname, short) {
			continue
		}
		out = append(out, line)
	}
	want := ip + " " + hostname
	if short != hostname {
		want += " " + short
	}
	out = append(out, want)
	return strings.Join(out, "\n") + "\n"
}

func hostsLineDrops(t, hostname, short string) bool {
	if i := strings.Index(t, "#"); i >= 0 {
		t = t[:i]
	}
	f := strings.Fields(t)
	if len(f) == 0 {
		return false
	}
	if f[0] == "127.0.1.1" {
		return true
	}
	for _, n := range f[1:] {
		if n == hostname || n == short {
			return true
		}
	}
	return false
}

func wordAfter(fields []string, key string) string {
	for i, f := range fields {
		if f == key && i+1 < len(fields) {
			return fields[i+1]
		}
	}
	return ""
}

// ParsePrimary bepaalt de primaire netwerkkaart uit de uitvoer van
// `ip -4 route get 1.1.1.1` (routeOut, bv. "1.1.1.1 via 192.168.1.1 dev eth0 src 192.168.1.10 uid 0")
// en `ip -4 -o addr show dev <iface>` (addrOut, bv. "2: eth0    inet 192.168.1.10/24 brd 192.168.1.255 scope global eth0").
// Iface = woord na "dev", IP = woord na "src", Gateway = woord na "via" (leeg als er geen via is),
// CIDR = het "inet"-adres uit addrOut dat bij IP hoort. Ontbreekt dev, src of een passende inet-regel:
// fout in het Nederlands met wat er gevonden is (zonder geheimen).
func ParsePrimary(routeOut, addrOut string) (PrimaryNet, error) {
	rf := strings.Fields(routeOut)
	n := PrimaryNet{Iface: wordAfter(rf, "dev"), IP: wordAfter(rf, "src"), Gateway: wordAfter(rf, "via")}
	if n.Iface == "" || n.IP == "" {
		return PrimaryNet{}, fmt.Errorf("primaire netwerkkaart niet gevonden: route-uitvoer mist dev of src (gevonden: %q)", strings.TrimSpace(routeOut))
	}
	for _, line := range strings.Split(addrOut, "\n") {
		cidr := wordAfter(strings.Fields(line), "inet")
		if ip, _, _ := strings.Cut(cidr, "/"); cidr != "" && ip == n.IP {
			n.CIDR = cidr
			return n, nil
		}
	}
	return PrimaryNet{}, fmt.Errorf("geen inet-adres %s gevonden op kaart %s (gevonden: %q)", n.IP, n.Iface, strings.TrimSpace(addrOut))
}

// BuildInterfaces bouwt /etc/network/interfaces met vmbr0 op de primaire kaart. Exact (tab = 8 spaties
// bij de inspringing, regels eindigen op newline):
//
//	auto lo
//	iface lo inet loopback
//
//	iface <iface> inet manual
//
//	auto vmbr0
//	iface vmbr0 inet static
//	        address <cidr>
//	        gateway <gateway>      (alleen als Gateway niet leeg is)
//	        bridge-ports <iface>
//	        bridge-stp off
//	        bridge-fd 0
func BuildInterfaces(n PrimaryNet) string {
	var b strings.Builder
	b.WriteString("auto lo\niface lo inet loopback\n\n")
	b.WriteString("iface " + n.Iface + " inet manual\n\n")
	b.WriteString("auto vmbr0\niface vmbr0 inet static\n")
	b.WriteString("        address " + n.CIDR + "\n")
	if n.Gateway != "" {
		b.WriteString("        gateway " + n.Gateway + "\n")
	}
	b.WriteString("        bridge-ports " + n.Iface + "\n")
	b.WriteString("        bridge-stp off\n        bridge-fd 0\n")
	return b.String()
}
