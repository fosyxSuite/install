package adapters

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

// StatusLXC leest de containerlijst van de node (GET /nodes/{node}/lxc) en zoekt
// vmid erin. Niet gevonden is geen fout.
func (p *RealProxmox) StatusLXC(ctx context.Context, vmid int) (string, bool, error) {
	var out struct {
		Data []struct {
			VMID   json.Number `json:"vmid"`
			Status string      `json:"status"`
		} `json:"data"`
	}
	if err := p.do(ctx, http.MethodGet, fmt.Sprintf("/nodes/%s/lxc", p.Node), nil, &out); err != nil {
		return "", false, err
	}
	want := strconv.Itoa(vmid)
	for _, c := range out.Data {
		if c.VMID.String() == want {
			return c.Status, true, nil
		}
	}
	return "", false, nil
}
