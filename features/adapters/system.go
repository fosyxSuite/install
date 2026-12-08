package adapters

import (
	"context"
	"errors"
)

// ErrNotImplemented: de echte adapter kan deze opvraging nog niet.
var ErrNotImplemented = errors.New("niet geïmplementeerd")

// DefaultDNSName is de naam die de nephost als DNS-test meldt.
const DefaultDNSName = "install.fosyx.com"

// SystemInfo zijn de ruwe metingen van de host, zonder oordeel. Elke meting
// heeft een eigen foutveld; een mislukte meting laat de andere ongemoeid.
type SystemInfo struct {
	CPUCores int   `json:"cpu_cores"`
	CPUErr   error `json:"-"`

	MemoryMB  int   `json:"memory_mb"`
	MemoryErr error `json:"-"`

	DiskFreeGB int   `json:"disk_free_gb"`
	DiskErr    error `json:"-"`

	NetworkOK  bool  `json:"network_ok"`
	NetworkErr error `json:"-"`

	// ClockSkewSeconds: verschil met de lokale machine (host min lokaal).
	ClockSkewSeconds int   `json:"clock_skew_seconds"`
	ClockErr         error `json:"-"`

	DNSOK   bool   `json:"dns_ok"`
	DNSName string `json:"dns_name"` // de geteste naam
	DNSErr  error  `json:"-"`

	InternetOK  bool  `json:"internet_ok"`
	InternetErr error `json:"-"`
}

// DefaultFakeSystemInfo is een goede nephost: 4 kernen, 8192 MB, 100 GB, alles bereikbaar, klok gelijk.
func DefaultFakeSystemInfo() SystemInfo {
	return SystemInfo{CPUCores: 4, MemoryMB: 8192, DiskFreeGB: 100, NetworkOK: true,
		ClockSkewSeconds: 0, DNSOK: true, DNSName: DefaultDNSName, InternetOK: true}
}

// SetSystemInfo vervangt de metingen van de nephost (bv. 2048 MB, klokverschil of een DNS-fout).
func (f *FakeProxmox) SetSystemInfo(info SystemInfo) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sc.System = &info
}

// SystemInfo geeft de ingestelde metingen (Scenario.System), of de standaardwaarden.
func (f *FakeProxmox) SystemInfo(ctx context.Context) (SystemInfo, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.sc.System != nil {
		return *f.sc.System, nil
	}
	return DefaultFakeSystemInfo(), nil
}

// SystemInfo: nog niet gebouwd voor de echte host; geeft een leesbare fout, geen paniek.
func (p *RealProxmox) SystemInfo(ctx context.Context) (SystemInfo, error) {
	return SystemInfo{}, ErrNotImplemented
}
