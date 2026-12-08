package plan

import (
	"errors"
	"fmt"
	"fosyxinstaller/features/adapters"
	"net/netip"
)

// Alle fouten zijn fmt.Errorf("%w: <uitleg>", adapters.ErrUsage) met import
// "fosyxinstaller/features/adapters", zodat adapters.ExitCode 2 geeft.

// ValidateNaam controleert een containernaam volgens hostnaam-regels (RFC 1123):
// 1 tot 63 tekens, alleen letters, cijfers en koppelteken, geen koppelteken aan begin of eind.
// De foutmelding noemt de regels, bv.
// `ongeldige naam "-fosyx_": gebruik 1-63 tekens: letters, cijfers en koppelteken, niet beginnend of eindigend met een koppelteken (hostnaam-regels, RFC 1123)`.
func ValidateNaam(naam string) error {
	if len(naam) < 1 || len(naam) > 63 || naam[0] == '-' || naam[len(naam)-1] == '-' {
		return fmt.Errorf("%w: ongeldige naam %q: gebruik 1-63 tekens: letters, cijfers en koppelteken, niet beginnend of eindigend met een koppelteken (hostnaam-regels, RFC 1123)", adapters.ErrUsage, naam)
	}
	for i := 0; i < len(naam); i++ {
		c := naam[i]
		isLetter := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
		isCijfer := c >= '0' && c <= '9'
		if !isLetter && !isCijfer && c != '-' {
			return fmt.Errorf("%w: ongeldige naam %q: gebruik 1-63 tekens: letters, cijfers en koppelteken, niet beginnend of eindigend met een koppelteken (hostnaam-regels, RFC 1123)", adapters.ErrUsage, naam)
		}
	}
	return nil
}

// ValidateDomein controleert een DNS-naam: labels gescheiden door punten, elk label
// volgens dezelfde regels als ValidateNaam (1-63 tekens), totaal maximaal 253 tekens,
// geen lege labels, een optionele eindpunt is niet toegestaan. "fosyx.example" is geldig,
// "localhost" ook. Fout noemt de bedoeling, bv. "verwacht een geldig domein, zoals fosyx.example".
func ValidateDomein(domein string) error {
	fout := fmt.Errorf("%w: verwacht een geldig domein, zoals fosyx.example", adapters.ErrUsage)
	if len(domein) == 0 || len(domein) > 253 {
		return fout
	}
	start := 0
	for i := 0; i <= len(domein); i++ {
		if i == len(domein) || domein[i] == '.' {
			if ValidateNaam(domein[start:i]) != nil {
				return fout
			}
			start = i + 1
		}
	}
	return nil
}

// ValidateIP controleert dat ip een IPv4- of IPv6-adres in CIDR-notatie is (net/netip ParsePrefix).
// Fout: `ongeldig IP "abc": verwacht IP in CIDR-notatie, zoals 192.168.1.50/24`.
func ValidateIP(ip string) error {
	if _, err := netip.ParsePrefix(ip); err != nil {
		return fmt.Errorf("ongeldig IP %q: verwacht IP in CIDR-notatie, zoals 192.168.1.50/24", ip)
	}
	return nil
}

// GatewayInSubnet controleert dat gateway een geldig IP (zonder /prefix) is, van dezelfde
// adresfamilie, binnen het subnet van ip (CIDR, al geldig) en niet gelijk aan het eigen adres.
// Fout bij buiten subnet noemt het subnet, bv. `gateway 10.0.0.1 ligt niet in subnet 192.168.1.0/24`.
// Ongeldig gateway-adres: "verwacht gateway als IP-adres, zoals 192.168.1.1".
func GatewayInSubnet(ip, gateway string) error {
	gw, err := netip.ParseAddr(gateway)
	if err != nil || gw.Zone() != "" {
		return errors.New("verwacht gateway als IP-adres, zoals 192.168.1.1")
	}
	prefix, err := netip.ParsePrefix(ip)
	if err != nil {
		return fmt.Errorf("ongeldig ip-adres %q: %w", ip, err)
	}
	if prefix.Addr().Is4() != gw.Is4() {
		return fmt.Errorf("gateway %s en ip %s hebben verschillende adresfamilie", gateway, ip)
	}
	if gw == prefix.Addr() {
		return fmt.Errorf("gateway %s mag niet gelijk zijn aan het eigen adres", gateway)
	}
	if !prefix.Contains(gw) {
		return fmt.Errorf("gateway %s ligt niet in subnet %s", gateway, prefix.Masked())
	}
	return nil
}

// ValidateNetwerk controleert de netwerkkeuzes. Met k.DHCP: IP en Gateway moeten leeg zijn
// (anders fout "met --dhcp zijn IP en gateway niet toegestaan"). Zonder DHCP: IP via ValidateIP
// (leeg is ook een fout met het verwachte formaat), Gateway verplicht (leeg: "gateway is verplicht
// zonder --dhcp") en via GatewayInSubnet.
func ValidateNetwerk(k Keuzes) error {
	if k.DHCP {
		if k.IP != "" || k.Gateway != "" {
			return fmt.Errorf("%w: met --dhcp zijn IP en gateway niet toegestaan", adapters.ErrUsage)
		}
		return nil
	}
	if err := ValidateIP(k.IP); err != nil {
		return fmt.Errorf("%w: %v", adapters.ErrUsage, err)
	}
	if k.Gateway == "" {
		return fmt.Errorf("%w: gateway is verplicht zonder --dhcp", adapters.ErrUsage)
	}
	if err := GatewayInSubnet(k.IP, k.Gateway); err != nil {
		return fmt.Errorf("%w: %v", adapters.ErrUsage, err)
	}
	return nil
}
