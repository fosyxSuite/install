// Package platform bevat de gedeelde basis volgens het platform-contract.
// Auth en Broker zijn eenvoudige implementaties die de CLI niet gebruikt.
package platform

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/jmoiron/sqlx"
)

// Deps bundelt de gedeelde afhankelijkheden van een feature.
type Deps struct {
	DB     *sqlx.DB
	Now    func() time.Time
	Events *Broker
	Auth   *Auth
}

// Principal is de ingelogde gebruiker.
type Principal struct {
	Username string
	Role     string
}

type ctxKey struct{}

// WithPrincipal zet de gebruiker in de context.
func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, ctxKey{}, p)
}

// PrincipalFrom haalt de gebruiker uit de context.
func PrincipalFrom(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(ctxKey{}).(Principal)
	return p, ok
}

// Auth is een minimale authenticatie (ongebruikt in de CLI).
type Auth struct{ Secret []byte }

// NewAuth maakt een Auth met het gegeven geheim.
func NewAuth(secret string) *Auth { return &Auth{Secret: []byte(secret)} }

// Protect eist een Principal in de context (401) en eventueel een rol (403).
func (a *Auth) Protect(h http.HandlerFunc, roles ...string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, ok := PrincipalFrom(r.Context())
		if !ok {
			WriteError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		if len(roles) > 0 && !hasRole(roles, p.Role) {
			WriteError(w, http.StatusForbidden, "forbidden")
			return
		}
		h(w, r)
	})
}

func hasRole(roles []string, role string) bool {
	for _, r := range roles {
		if r == role {
			return true
		}
	}
	return false
}

// Broker is een eenvoudige in-memory berichtenbus.
type Broker struct {
	mu   sync.Mutex
	buf  int
	subs map[string][]chan any
}

// NewBroker maakt een Broker met buffergrootte per abonnee.
func NewBroker(buffer int) *Broker {
	return &Broker{buf: buffer, subs: map[string][]chan any{}}
}

// Subscribe geeft een kanaal met berichten voor het onderwerp.
func (b *Broker) Subscribe(topic string) <-chan any {
	b.mu.Lock()
	defer b.mu.Unlock()
	ch := make(chan any, b.buf)
	b.subs[topic] = append(b.subs[topic], ch)
	return ch
}

// Publish stuurt een bericht naar alle abonnees; volle kanalen slaan het over.
func (b *Broker) Publish(topic string, v any) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, ch := range b.subs[topic] {
		select {
		case ch <- v:
		default:
		}
	}
}

// PathInt64 leest een positief geheel getal uit een padparameter.
func PathInt64(r *http.Request, name string) (int64, bool) {
	n, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil || n <= 0 {
		return 0, false
	}
	return n, true
}

// ReadJSON leest de body als JSON; bij false is 400/413 al beantwoord.
func ReadJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			WriteError(w, http.StatusRequestEntityTooLarge, "request too large")
		} else {
			WriteError(w, http.StatusBadRequest, "invalid json")
		}
		return false
	}
	return true
}

// WriteJSON schrijft v als JSON met de status.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// WriteError schrijft {"error": msg} met de status.
func WriteError(w http.ResponseWriter, status int, msg string) {
	WriteJSON(w, status, map[string]string{"error": msg})
}
