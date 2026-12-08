package adapters

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRealProxmoxAgainstStubServer(t *testing.T) {
	const secret = "TOPGEHEIM"
	mux := http.NewServeMux()
	check := func(w http.ResponseWriter, r *http.Request) bool {
		if r.Header.Get("Authorization") != "PVEAPIToken=root@pam!fosyx="+secret {
			http.Error(w, "nee", http.StatusUnauthorized)
			return false
		}
		return true
	}
	mux.HandleFunc("/api2/json/version", func(w http.ResponseWriter, r *http.Request) {
		if check(w, r) {
			w.Write([]byte(`{"data":{"version":"8.2.4"}}`))
		}
	})
	mux.HandleFunc("/api2/json/nodes/pve/storage", func(w http.ResponseWriter, r *http.Request) {
		if check(w, r) {
			w.Write([]byte(`{"data":[{"storage":"local-lvm","type":"lvmthin","content":"rootdir,images","avail":1000,"active":1}]}`))
		}
	})
	mux.HandleFunc("/api2/json/access/permissions", func(w http.ResponseWriter, r *http.Request) {
		if check(w, r) {
			w.Write([]byte(`{"data":{"/":{"Sys.Audit":1,"VM.Allocate":1}}}`))
		}
	})
	mux.HandleFunc("/api2/json/nodes/pve/lxc/100/status/start", func(w http.ResponseWriter, r *http.Request) {
		if check(w, r) && r.Method == http.MethodPost {
			w.Write([]byte(`{"data":"UPID:x"}`))
		}
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	ctx := context.Background()
	p := NewRealProxmox(srv.URL, "pve", "root@pam!fosyx", secret, "", nil)
	if v, err := p.Version(ctx); err != nil || v != "8.2.4" {
		t.Errorf("versie %q %v", v, err)
	}
	st, err := p.Storages(ctx)
	if err != nil || len(st) != 1 || !st[0].Active || st[0].Content[0] != "rootdir" || st[0].FreeBytes != 1000 {
		t.Errorf("opslag %+v %v", st, err)
	}
	if pr, err := p.Permissions(ctx); err != nil || len(pr) != 2 || pr[0] != "Sys.Audit" {
		t.Errorf("rechten %v %v", pr, err)
	}
	if err := p.StartLXC(ctx, 100); err != nil {
		t.Errorf("start: %v", err)
	}
	bad := NewRealProxmox(srv.URL, "pve", "root@pam!fosyx", "fout", "", nil)
	if _, err := bad.Version(ctx); err == nil || strings.Contains(err.Error(), "fout") && strings.Contains(err.Error(), "PVEAPIToken") {
		t.Errorf("verwachtte 401 zonder geheim in melding: %v", err)
	} else if !strings.Contains(err.Error(), "401") {
		t.Errorf("melding noemt statuscode niet: %v", err)
	}
}

func TestExecInLXCQuotes(t *testing.T) {
	var got string
	p := &RealProxmox{SSH: runRecorder(func(cmd string) { got = cmd })}
	if _, err := p.ExecInLXC(context.Background(), 101, []string{"sh", "-c", "echo 'hi'"}); err != nil {
		t.Fatal(err)
	}
	want := `pct exec 101 -- 'sh' '-c' 'echo '\''hi'\'''`
	if got != want {
		t.Errorf("kreeg %s, wil %s", got, want)
	}
	if _, err := (&RealProxmox{}).ExecInLXC(context.Background(), 1, nil); err == nil {
		t.Error("zonder SSH moet falen")
	}
}

type runRecorder func(cmd string)

func (r runRecorder) Connect(context.Context, SSHTarget) error                   { return nil }
func (r runRecorder) HostKeyFingerprint(context.Context, string) (string, error) { return "", nil }
func (r runRecorder) Run(_ context.Context, cmd string) (ExecResult, error) {
	r(cmd)
	return ExecResult{}, nil
}
func (r runRecorder) Close() error { return nil }
