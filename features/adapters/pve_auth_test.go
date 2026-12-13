package adapters

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

type authServer struct {
	mu    sync.Mutex
	calls []string
	forms []string
}

// newAuthServer bootst een nep-Proxmox met inloggen (pw "goed"; "tfa" geeft een uitdaging; code 123456 is goed).
func newAuthServer(t *testing.T) (*RealPVEAuth, *authServer) {
	t.Helper()
	st := &authServer{}
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		st.mu.Lock()
		st.calls = append(st.calls, r.Method+" "+r.URL.Path)
		st.forms = append(st.forms, r.Form.Encode()+" cookie="+r.Header.Get("Cookie")+" csrf="+r.Header.Get("CSRFPreventionToken"))
		st.mu.Unlock()
		switch {
		case r.URL.Path == "/api2/json/access/ticket" && r.Form.Get("tfa-challenge") != "":
			if r.Form.Get("password") != "totp:123456" {
				http.Error(w, "geheim 123456 fout", 401)
				return
			}
			_, _ = w.Write([]byte(`{"data":{"ticket":"PVE:root@pam:REAL","CSRFPreventionToken":"CSRF","username":"root@pam"}}`))
		case r.URL.Path == "/api2/json/access/ticket":
			switch r.Form.Get("password") {
			case "goed":
				_, _ = w.Write([]byte(`{"data":{"ticket":"PVE:root@pam:REAL","CSRFPreventionToken":"CSRF","username":"root@pam"}}`))
			case "tfa":
				_, _ = w.Write([]byte(`{"data":{"NeedTFA":1,"ticket":"PVE:!tfa!{\"totp\":true,\"recovery\":\"available\"}","CSRFPreventionToken":"CSRF","username":"root@pam"}}`))
			default:
				http.Error(w, "authentication failure", 401)
			}
		case strings.Contains(r.URL.Path, "/access/users/root@pam/token/") && r.Method == "POST":
			_, _ = w.Write([]byte(`{"data":{"full-tokenid":"x","value":"TOKENGEHEIM"}}`))
		case strings.Contains(r.URL.Path, "/access/users/root@pam/token/") && r.Method == "DELETE":
			_, _ = w.Write([]byte(`{"data":null}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	sum := sha256.Sum256(srv.Certificate().Raw)
	return NewRealPVEAuth(srv.URL, hex.EncodeToString(sum[:])), st
}

func TestPVEAuthFlowLoginCreateDeleteInOrder(t *testing.T) {
	a, st := newAuthServer(t)
	ctx := context.Background()
	s, err := a.Login(ctx, "root@pam", "goed")
	if err != nil || s.NeedTFA || s.User != "root@pam" {
		t.Fatalf("%v %v", s, err)
	}
	secret, err := a.CreateToken(ctx, s, "fosyx-installer-abc123")
	if err != nil || secret != "TOKENGEHEIM" {
		t.Fatalf("%q %v", secret, err)
	}
	if err := a.DeleteToken(ctx, s, "fosyx-installer-abc123"); err != nil {
		t.Fatal(err)
	}
	want := []string{"POST /api2/json/access/ticket", "POST /api2/json/access/users/root@pam/token/fosyx-installer-abc123", "DELETE /api2/json/access/users/root@pam/token/fosyx-installer-abc123"}
	if strings.Join(st.calls, "|") != strings.Join(want, "|") {
		t.Fatalf("aanroepen %v", st.calls)
	}
	if !strings.Contains(st.forms[1], "privsep=0") || !strings.Contains(st.forms[1], "PVEAuthCookie=") || !strings.Contains(st.forms[1], "csrf=CSRF") {
		t.Fatalf("token zonder privsep=0, cookie of csrf: %q", st.forms[1])
	}
}

func TestPVEAuthWrongPasswordIsRejectedWithoutLeak(t *testing.T) {
	a, _ := newAuthServer(t)
	_, err := a.Login(context.Background(), "root@pam", "FOUTWACHTWOORD")
	if !errors.Is(err, ErrLoginRejected) || strings.Contains(err.Error(), "FOUTWACHTWOORD") {
		t.Fatalf("%v", err)
	}
}

func TestPVEAuthTOTPChallengeAndCodes(t *testing.T) {
	a, _ := newAuthServer(t)
	ctx := context.Background()
	s, err := a.Login(ctx, "root@pam", "tfa")
	if err != nil || !s.NeedTFA || !TFASupported(s.TFATypes) {
		t.Fatalf("%v %v", s, err)
	}
	if _, err := a.AnswerTFA(ctx, s, "000000"); !errors.Is(err, ErrTFACodeWrong) || strings.Contains(err.Error(), "123456") {
		t.Fatalf("foute code: %v", err)
	}
	real, err := a.AnswerTFA(ctx, s, "123456")
	if err != nil || real.NeedTFA || real.Ticket != "PVE:root@pam:REAL" {
		t.Fatalf("%v %v", real, err)
	}
}

func TestPVEAuthErrorsNeverContainBody(t *testing.T) {
	a, _ := newAuthServer(t)
	_, err := a.CreateToken(context.Background(), PVESession{User: "root@pam", Ticket: "T"}, "x")
	if err != nil && strings.Contains(err.Error(), "TOKENGEHEIM") {
		t.Fatal("lek")
	}
}
