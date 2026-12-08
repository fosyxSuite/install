package adapters

import (
	"fmt"
	"strings"
)

// NewSet bouwt de adapters voor de gekozen soort. Fake: nep-adapters met het
// scenario; is rc.FakeStatePath gezet, dan onthoudt de nephost zijn containers
// in dat bestand (PersistentFake). Real: vraagt Address, TokenID en Secret
// (anders fout die ErrUsage omwikkelt, zonder het geheim te noemen).
func NewSet(kind string, sc Scenario, rc RealConfig) (Set, error) {
	if kind == AdapterFake {
		var pm ProxmoxClient = NewFakeProxmox(sc)
		if rc.FakeStatePath != "" {
			pm = NewPersistentFake(sc, rc.FakeStatePath)
		}
		return Set{Kind: kind, Proxmox: pm, SSH: NewFakeSSH(sc)}, nil
	}
	if rc.Address == "" || rc.TokenID == "" || rc.Secret == "" {
		return Set{}, fmt.Errorf("%w: voor --adapter real zijn --address, --token-id en de omgevingsvariabele %s nodig (of gebruik --adapter fake)",
			ErrUsage, EnvToken)
	}
	node := rc.Node
	if node == "" {
		node = "pve"
	}
	ssh := NewRealSSH()
	pm := NewRealProxmox(baseURL(rc.Address), node, rc.TokenID, rc.Secret, rc.CertFingerprint, ssh)
	return Set{Kind: kind, Proxmox: pm, SSH: ssh}, nil
}

// baseURL maakt van een adres een URL; zonder schema wordt het https://<adres>:8006.
func baseURL(addr string) string {
	if strings.Contains(addr, "://") {
		return addr
	}
	if strings.Contains(addr, ":") && !strings.Contains(addr, "]") && strings.Count(addr, ":") == 1 {
		return "https://" + addr
	}
	return "https://" + addr + ":8006"
}
