package adapters

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"strings"
)

// ErrCoreIPNotImplemented is de fout van een Core-adapter die zijn adres nog niet kan geven.
var ErrCoreIPNotImplemented = errors.New("het IPv4-adres van de Core-container kan nog niet worden bepaald")

// fakeCoreIPv4 is het vaste adres van de nep-Core-container.
const fakeCoreIPv4 = "192.168.100.10"

// CoreAddresser is optioneel voor een Core-adapter: geeft het IPv4-adres van de Core-container.
type CoreAddresser interface {
	IPv4(ctx context.Context) (string, error)
}

// IPv4 geeft het vaste nepadres van de Core-container.
func (f *FakeCore) IPv4(ctx context.Context) (string, error) {
	return fakeCoreIPv4, nil
}

// IPv4 geeft het eerste niet-loopback IPv4-adres van de Core-container (c.vmid).
// Hersteld: was een stub; leest `ip -4 -o addr show` via ExecInLXC en slaat 127.x en IPv6 over.
func (c *RealCore) IPv4(ctx context.Context) (string, error) {
	if c.PM == nil {
		return "", fmt.Errorf("IPv4-adres van de Core-container opvragen is mislukt: geen host")
	}
	res, err := c.PM.ExecInLXC(ctx, c.vmid, []string{"ip", "-4", "-o", "addr", "show"})
	if err != nil {
		return "", fmt.Errorf("IPv4-adres van de Core-container opvragen is mislukt: container niet bereikbaar")
	}
	if res.ExitCode != 0 {
		return "", fmt.Errorf("IPv4-adres van de Core-container opvragen is mislukt (exitcode %d)", res.ExitCode)
	}
	for _, line := range strings.Split(res.Stdout, "\n") {
		f := strings.Fields(line)
		for i := 0; i+1 < len(f); i++ {
			if f[i] != "inet" {
				continue
			}
			addr := f[i+1]
			if j := strings.Index(addr, "/"); j >= 0 {
				addr = addr[:j]
			}
			a, perr := netip.ParseAddr(addr)
			if perr != nil || !a.Is4() || a.IsLoopback() {
				continue
			}
			return addr, nil
		}
	}
	return "", fmt.Errorf("geen IPv4-adres gevonden in de Core-container")
}
