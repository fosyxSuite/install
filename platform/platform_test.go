package platform

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProtect(t *testing.T) {
	a := NewAuth("x")
	h := a.Protect(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }, "admin")
	cases := []struct {
		name string
		p    *Principal
		want int
	}{
		{"niet ingelogd", nil, 401},
		{"verkeerde rol", &Principal{Username: "u", Role: "user"}, 403},
		{"juiste rol", &Principal{Username: "u", Role: "admin"}, 204},
	}
	for _, c := range cases {
		r := httptest.NewRequest("GET", "/", nil)
		if c.p != nil {
			r = r.WithContext(WithPrincipal(r.Context(), *c.p))
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != c.want {
			t.Errorf("%s: kreeg %d, wil %d", c.name, w.Code, c.want)
		}
	}
}

func TestBrokerPublish(t *testing.T) {
	b := NewBroker(2)
	ch := b.Subscribe("t")
	b.Publish("t", "hallo")
	if got := <-ch; got != "hallo" {
		t.Fatalf("kreeg %v", got)
	}
}
