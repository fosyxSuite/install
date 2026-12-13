package adapters

import (
	"context"
	"fmt"
	"net/http"
	"sort"
)

// NodeLister is de optionele uitbreiding van een echte Proxmox-client: de nodes van het cluster.
type NodeLister interface {
	Nodes(ctx context.Context) ([]string, error)
}

// Nodes geeft de namen van de nodes die Proxmox teruggeeft, gesorteerd.
// Lees GET /nodes via p.do (zoals Version in real_proxmox.go): {"data":[{"node":"pve1",...}]}.
// Lege lijst is een fout met leesbare tekst ("Proxmox meldt geen nodes"). Het geheim komt nooit in een fout.
func (p *RealProxmox) Nodes(ctx context.Context) ([]string, error) {
	var out struct {
		Data []struct {
			Node string `json:"node"`
		} `json:"data"`
	}
	if err := p.do(ctx, http.MethodGet, "/nodes", nil, &out); err != nil {
		return nil, err
	}
	if len(out.Data) == 0 {
		return nil, fmt.Errorf("Proxmox meldt geen nodes")
	}
	names := make([]string, 0, len(out.Data))
	for _, d := range out.Data {
		names = append(names, d.Node)
	}
	sort.Strings(names)
	return names, nil
}
