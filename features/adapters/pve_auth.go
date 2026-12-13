package adapters

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Foutwaarden van het inloggen. De teksten bevatten nooit een wachtwoord, code, ticket of geheim.
var (
	ErrLoginRejected  = errors.New("Inloggen bij Proxmox mislukt: gebruikersnaam of wachtwoord onjuist")
	ErrTFAUnsupported = errors.New("Proxmox vraagt een tweede factor die de wizard niet kan afhandelen (alleen TOTP). " +
		"Maak het API-token handmatig in Proxmox en gebruik FOSYX_PVE_TOKEN met --token-id")
	ErrTFACodeWrong = errors.New("de tweede-factorcode is onjuist")
)

// PVESession is een (tijdelijke) inlogsessie bij Proxmox. Ticket en CSRF zijn geheimen:
// String en GoString tonen ze nooit.
type PVESession struct {
	User     string
	Ticket   string   // ticket, of bij NeedTFA de tweede-factoruitdaging
	CSRF     string   // CSRFPreventionToken
	NeedTFA  bool     // er is nog een tweede factor nodig
	TFATypes []string // gesorteerde typen uit de uitdaging, bv. ["recovery","totp"]
}

func (s PVESession) String() string   { return "PVESession(" + s.User + ")" }
func (s PVESession) GoString() string { return s.String() }

// PVEAuth logt in met gebruikersnaam en wachtwoord en beheert een tijdelijk API-token.
type PVEAuth interface {
	// Login doet POST /access/ticket. Ongeldige gegevens (401) geven ErrLoginRejected.
	Login(ctx context.Context, user, password string) (PVESession, error)
	// AnswerTFA stuurt een TOTP-code (6 cijfers) mee met de uitdaging en geeft de echte sessie
	// (NeedTFA=false). Een afgewezen code geeft ErrTFACodeWrong.
	AnswerTFA(ctx context.Context, s PVESession, code string) (PVESession, error)
	// CreateToken maakt token <name> voor s.User met privsep=0 en geeft het geheim (data.value).
	CreateToken(ctx context.Context, s PVESession, name string) (string, error)
	// DeleteToken verwijdert token <name> van s.User.
	DeleteToken(ctx context.Context, s PVESession, name string) error
}

// RealPVEAuth is de echte implementatie tegen /api2/json.
type RealPVEAuth struct {
	BaseURL         string
	CertFingerprint string
	HTTP            *http.Client
}

// NewRealPVEAuth: BaseURL = baseURL(address) (zie adapters.go); certFP optioneel.
func NewRealPVEAuth(address, certFP string) *RealPVEAuth {
	return &RealPVEAuth{BaseURL: baseURL(address), CertFingerprint: certFP,
		HTTP: &http.Client{Timeout: 30 * time.Second}}
}

// authDo roept BaseURL+"/api2/json"+path aan. Neem het transport (pinnedTransport bij CertFingerprint),
// de statuscontrole en het JSON-decoderen over uit RealProxmox.do (real_proxmox.go) en pas aan:
// geen Authorization-header; is s != nil, zet dan header "Cookie: PVEAuthCookie=<url-escaped Ticket>" en bij
// andere methoden dan GET ook "CSRFPreventionToken: <CSRF>". Form-body (POST) als form != nil.
// Bij status buiten 2xx: een fout met methode, pad en statuscode (bv. "status 401") maar NOOIT de body,
// het wachtwoord, ticket of een andere formulierwaarde. Geef de statuscode ook terug zodat de aanroeper
// 401 kan herkennen (bv. een eigen type authStatusError{Status int} met Error()).
func (a *RealPVEAuth) authDo(ctx context.Context, method, path string, form url.Values, s *PVESession, out any) error {
	var body io.Reader
	if form != nil && (method == http.MethodPost || method == http.MethodPut) {
		body = strings.NewReader(form.Encode())
	}
	req, err := http.NewRequestWithContext(ctx, method, a.BaseURL+"/api2/json"+path, body)
	if err != nil {
		return fmt.Errorf("ongeldig verzoek %s %s", method, path)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if s != nil {
		req.Header.Set("Cookie", "PVEAuthCookie="+url.QueryEscape(s.Ticket))
		if method != http.MethodGet {
			req.Header.Set("CSRFPreventionToken", s.CSRF)
		}
	}
	if a.HTTP == nil {
		a.HTTP = &http.Client{Timeout: 30 * time.Second}
	}
	if a.CertFingerprint != "" {
		a.HTTP.Transport = pinnedTransport(a.CertFingerprint)
	}
	resp, err := a.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("Proxmox API %s %s mislukt: %s", method, path, transportReason(err))
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return fmt.Errorf("Proxmox API %s %s: lezen mislukt", method, path)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return authStatusError{Method: method, Path: path, Status: resp.StatusCode}
	}
	if out != nil {
		if err := json.Unmarshal(data, out); err != nil {
			return fmt.Errorf("Proxmox API %s %s: ongeldig antwoord", method, path)
		}
	}
	return nil
}

// Login: POST /access/ticket met form username en password. Status 401 -> ErrLoginRejected. Antwoord
// data: ticket, CSRFPreventionToken, username, NeedTFA (1 = tweede factor nodig). Bij NeedTFA: NeedTFA=true,
// Ticket = de uitdaging en TFATypes = ParseTFAChallenge(ticket). Andere fouten: de fout van authDo (zonder wachtwoord).
func (a *RealPVEAuth) Login(ctx context.Context, user, password string) (PVESession, error) {
	var out struct {
		Data struct {
			Ticket   string `json:"ticket"`
			CSRF     string `json:"CSRFPreventionToken"`
			Username string `json:"username"`
			NeedTFA  any    `json:"NeedTFA"`
		} `json:"data"`
	}
	err := a.authDo(ctx, http.MethodPost, "/access/ticket", url.Values{"username": {user}, "password": {password}}, nil, &out)
	if isAuthStatus(err, 401) {
		return PVESession{}, ErrLoginRejected
	}
	if err != nil {
		return PVESession{}, err
	}
	s := PVESession{User: user, Ticket: out.Data.Ticket, CSRF: out.Data.CSRF}
	if out.Data.Username != "" {
		s.User = out.Data.Username
	}
	if truthy(out.Data.NeedTFA) {
		s.NeedTFA = true
		types, perr := ParseTFAChallenge(s.Ticket)
		if perr != nil { // nieuwere Proxmox-versies geven de uitdaging URL-gecodeerd
			if raw, uerr := url.QueryUnescape(s.Ticket); uerr == nil {
				types, _ = ParseTFAChallenge(raw)
			}
		}
		s.TFATypes = types
	}
	if s.Ticket == "" {
		return PVESession{}, errors.New("Proxmox gaf geen inlogticket")
	}
	return s, nil
}

// AnswerTFA: POST /access/ticket met username=s.User, password="totp:"+code en "tfa-challenge"=s.Ticket
// (Proxmox VE 7/8). Status 401 -> ErrTFACodeWrong. Antwoord: ticket + CSRFPreventionToken van de echte sessie.
// Zoek zo nodig de exacte parameters op in de Proxmox API-viewer (pve.proxmox.com/pve-docs/api-viewer, /access/ticket).
func (a *RealPVEAuth) AnswerTFA(ctx context.Context, s PVESession, code string) (PVESession, error) {
	var out struct {
		Data struct {
			Ticket string `json:"ticket"`
			CSRF   string `json:"CSRFPreventionToken"`
		} `json:"data"`
	}
	form := url.Values{"username": {s.User}, "password": {"totp:" + code}, "tfa-challenge": {s.Ticket}}
	err := a.authDo(ctx, http.MethodPost, "/access/ticket", form, nil, &out)
	if isAuthStatus(err, 401) {
		return PVESession{}, ErrTFACodeWrong
	}
	if err != nil {
		return PVESession{}, err
	}
	if out.Data.Ticket == "" {
		return PVESession{}, errors.New("Proxmox gaf geen inlogticket")
	}
	return PVESession{User: s.User, Ticket: out.Data.Ticket, CSRF: out.Data.CSRF}, nil
}

// CreateToken: POST /access/users/<url-escaped User>/token/<name> met form privsep=0, met sessie s.
// Antwoord data.value is het geheim; leeg geheim = fout "Proxmox gaf geen tokengeheim".
func (a *RealPVEAuth) CreateToken(ctx context.Context, s PVESession, name string) (string, error) {
	var out struct {
		Data struct {
			Value string `json:"value"`
		} `json:"data"`
	}
	if err := a.authDo(ctx, http.MethodPost, tokenPath(s.User, name), url.Values{"privsep": {"0"}}, &s, &out); err != nil {
		return "", err
	}
	if out.Data.Value == "" {
		return "", errors.New("Proxmox gaf geen tokengeheim")
	}
	return out.Data.Value, nil
}

// DeleteToken: DELETE /access/users/<url-escaped User>/token/<name> met sessie s.
func (a *RealPVEAuth) DeleteToken(ctx context.Context, s PVESession, name string) error {
	return a.authDo(ctx, http.MethodDelete, tokenPath(s.User, name), nil, &s, nil)
}

// authStatusError is een HTTP-fout zonder body: alleen methode, pad en status.
type authStatusError struct {
	Method, Path string
	Status       int
}

func (e authStatusError) Error() string {
	return fmt.Sprintf("Proxmox API %s %s: status %d", e.Method, e.Path, e.Status)
}

func isAuthStatus(err error, status int) bool {
	var e authStatusError
	return errors.As(err, &e) && e.Status == status
}

// transportReason geeft de netwerkfout zonder formulierwaarden (de URL bevat geen geheimen).
func transportReason(err error) string {
	var ue *url.Error
	if errors.As(err, &ue) {
		return ue.Err.Error()
	}
	return err.Error()
}

func tokenPath(user, name string) string {
	return "/access/users/" + url.PathEscape(user) + "/token/" + url.PathEscape(name)
}

// truthy: Proxmox geeft NeedTFA als 1, "1" of true.
func truthy(v any) bool {
	switch x := v.(type) {
	case bool:
		return x
	case float64:
		return x != 0
	case string:
		return x != "" && x != "0"
	}
	return false
}
