package adapters

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRealStatusLXCReadsTheNodeList(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api2/json/nodes/pve/lxc", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"data":[{"vmid":100,"status":"running"},{"vmid":"101","status":"stopped"}]}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	p := NewRealProxmox(srv.URL, "pve", "root@pam!fosyx", "geheim", "", nil)

	for _, tc := range []struct {
		vmid   int
		state  string
		exists bool
	}{{100, "running", true}, {101, "stopped", true}, {102, "", false}} {
		st, ok, err := p.StatusLXC(context.Background(), tc.vmid)
		if err != nil || st != tc.state || ok != tc.exists {
			t.Errorf("vmid %d: %q %v %v", tc.vmid, st, ok, err)
		}
	}
}
