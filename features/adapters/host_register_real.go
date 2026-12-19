package adapters

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// RealCoreHosts praat met de Core-API als admin van Core.
// AANNAME: POST /api/v1/auth/login {"username","password"} → {"token"};
// GET /api/v1/hosts → lijst met {id,name,address,port,status};
// POST /api/v1/hosts {name,address,port,token_id,token_secret}.
type RealCoreHosts struct {
	BaseURL  string
	User     string
	password string
	Client   *http.Client
}

// NewRealCoreHosts maakt de client (wachtwoord blijft intern, nooit in String/fouten).
func NewRealCoreHosts(baseURL, user, password string) *RealCoreHosts {
	return &RealCoreHosts{BaseURL: baseURL, User: user, password: password, Client: &http.Client{}}
}

// ListHosts logt in (token alleen in het geheugen) en haalt GET /api/v1/hosts op.
// Core gebruikt een eigen certificaat: de verbinding naar het adres van de container
// mag zonder CA-controle, net als in core_real.go (kijk daar hoe de Health-check dat doet).
// Fouten noemen status en oorzaak, nooit wachtwoord of token.
func (c *RealCoreHosts) ListHosts(ctx context.Context) ([]CoreHost, error) {
	mask := func(s string) string {
		if c.password != "" {
			s = strings.ReplaceAll(s, c.password, "***")
		}
		return s
	}

	// Eigen certificaat van Core: geen CA-controle, zoals hierboven beschreven.
	client := c.Client
	if client == nil {
		client = &http.Client{}
	}
	if client.Transport == nil {
		client = &http.Client{
			Timeout: client.Timeout,
			Transport: &http.Transport{TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true, // Core-certificaat is zelfondertekend
			}},
		}
	}

	call := func(method, path, token string, in []byte, out any) error {
		var rd io.Reader
		if in != nil {
			rd = bytes.NewReader(in)
		}
		req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(c.BaseURL, "/")+path, rd)
		if err != nil {
			return fmt.Errorf("%s %s: ongeldig verzoek", method, path)
		}
		if in != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		resp, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("%s %s mislukt: %s", method, path, mask(err.Error()))
		}
		defer resp.Body.Close()
		data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
		if err != nil {
			return fmt.Errorf("%s %s: lezen mislukt: %s", method, path, mask(err.Error()))
		}
		if resp.StatusCode < 200 || resp.StatusCode > 299 {
			return fmt.Errorf("%s %s: status %d (%s)", method, path, resp.StatusCode, http.StatusText(resp.StatusCode))
		}
		if out == nil {
			return nil
		}
		if err := json.Unmarshal(data, out); err != nil {
			return fmt.Errorf("%s %s: ongeldig antwoord van Core", method, path)
		}
		return nil
	}

	payload, err := json.Marshal(map[string]string{"username": c.User, "password": c.password})
	if err != nil {
		return nil, errors.New("inloggen bij Core: verzoek maken mislukt")
	}
	var login struct {
		Token string `json:"token"`
	}
	if err := call(http.MethodPost, "/api/v1/auth/login", "", payload, &login); err != nil {
		return nil, fmt.Errorf("inloggen bij Core: %w", err)
	}
	if login.Token == "" {
		return nil, errors.New("inloggen bij Core: geen token in het antwoord")
	}

	var hosts []CoreHost
	if err := call(http.MethodGet, "/api/v1/hosts", login.Token, nil, &hosts); err != nil {
		return nil, fmt.Errorf("hosts ophalen: %w", err)
	}
	if hosts == nil {
		hosts = []CoreHost{}
	}
	return hosts, nil
}

// AddHost logt in en doet POST /api/v1/hosts met het token in de JSON-BODY (nooit in
// URL of argumenten). Status 409 of 4xx → fout met de melding van Core (zonder body-geheimen).
func (c *RealCoreHosts) AddHost(ctx context.Context, in CoreHostInput) error {
	// Eigen certificaat van Core: geen CA-controle, zoals in ListHosts.
	client := c.Client
	if client == nil {
		client = &http.Client{}
	}
	if client.Transport == nil {
		client = &http.Client{
			Timeout: client.Timeout,
			Transport: &http.Transport{TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true, // Core-certificaat is zelfondertekend
			}},
		}
	}

	// do voert één verzoek uit; fouten noemen status en de melding van Core, gemaskeerd.
	do := func(method, path, token string, payload []byte) ([]byte, error) {
		mask := func(s string) string {
			return maskCore(s, []string{c.password, in.TokenSecret, token})
		}
		var rd io.Reader
		if payload != nil {
			rd = bytes.NewReader(payload)
		}
		req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(c.BaseURL, "/")+path, rd)
		if err != nil {
			return nil, fmt.Errorf("%s %s: ongeldig verzoek", method, path)
		}
		if payload != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		resp, err := client.Do(req)
		if err != nil {
			return nil, fmt.Errorf("%s %s mislukt: %s", method, path, mask(err.Error()))
		}
		defer resp.Body.Close()
		data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
		if err != nil {
			return nil, fmt.Errorf("%s %s: lezen mislukt: %s", method, path, mask(err.Error()))
		}
		if resp.StatusCode < 200 || resp.StatusCode > 299 {
			var e struct {
				Error   string `json:"error"`
				Message string `json:"message"`
				Detail  string `json:"detail"`
			}
			msg := ""
			if json.Unmarshal(data, &e) == nil {
				for _, m := range []string{e.Message, e.Error, e.Detail} {
					if m != "" {
						msg = m
						break
					}
				}
			}
			if msg != "" {
				return nil, fmt.Errorf("%s %s: status %d (%s): %s", method, path, resp.StatusCode,
					http.StatusText(resp.StatusCode), mask(msg))
			}
			return nil, fmt.Errorf("%s %s: status %d (%s)", method, path, resp.StatusCode,
				http.StatusText(resp.StatusCode))
		}
		return data, nil
	}

	loginPayload, err := json.Marshal(map[string]string{"username": c.User, "password": c.password})
	if err != nil {
		return errors.New("inloggen bij Core: verzoek maken mislukt")
	}
	data, err := do(http.MethodPost, "/api/v1/auth/login", "", loginPayload)
	if err != nil {
		return fmt.Errorf("inloggen bij Core: %w", err)
	}
	var login struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(data, &login); err != nil {
		return errors.New("inloggen bij Core: ongeldig antwoord van Core")
	}
	if login.Token == "" {
		return errors.New("inloggen bij Core: geen token in het antwoord")
	}

	body, err := json.Marshal(map[string]any{
		"name":         in.Name,
		"address":      in.Address,
		"port":         in.Port,
		"token_id":     in.TokenID,
		"token_secret": in.TokenSecret,
	})
	if err != nil {
		return errors.New("host registreren: verzoek maken mislukt")
	}
	if _, err := do(http.MethodPost, "/api/v1/hosts", login.Token, body); err != nil {
		return fmt.Errorf("host registreren: %w", err)
	}
	return nil
}

// RealHostTokens voert pveum uit op de Proxmox-host. Run voert een argv uit (lokaal via
// os/exec op de Proxmox-host zelf, of via SSH); stdout is beschikbaar in ExecResult.
type RealHostTokens struct {
	Run func(ctx context.Context, argv []string) (ExecResult, error)
}

// pveumRun voert argv uit; fouten noemen de stap en stderr (nooit stdout).
func (t *RealHostTokens) pveumRun(ctx context.Context, step string, argv []string) (ExecResult, error) {
	res, err := t.Run(ctx, argv)
	if err != nil {
		return res, fmt.Errorf("%s: %w", step, err)
	}
	if res.ExitCode != 0 {
		detail := strings.TrimSpace(res.Stderr)
		if detail == "" {
			detail = fmt.Sprintf("exitcode %d", res.ExitCode)
		}
		return res, fmt.Errorf("%s: pveum: %s", step, detail)
	}
	return res, nil
}

// TokenExists: `pveum user token list root@pam --output-format json`; true als een
// item met tokenid "fosyx-core" voorkomt.
func (t *RealHostTokens) TokenExists(ctx context.Context) (bool, error) {
	if t.Run == nil {
		return false, errors.New("token controleren: geen pveum-uitvoering ingesteld")
	}
	res, err := t.pveumRun(ctx, "token controleren", pveumTokenListArgv())
	if err != nil {
		return false, err
	}
	var items []struct {
		TokenID string `json:"tokenid"`
	}
	if err := json.Unmarshal([]byte(res.Stdout), &items); err != nil {
		return false, errors.New("token controleren: pveum-antwoord is geen geldige JSON")
	}
	for _, it := range items {
		if it.TokenID == CoreTokenName {
			return true, nil
		}
	}
	return false, nil
}

// DeleteToken: `pveum user token remove root@pam fosyx-core`.
func (t *RealHostTokens) DeleteToken(ctx context.Context) error {
	if t.Run == nil {
		return errors.New("token verwijderen: geen pveum-uitvoering ingesteld")
	}
	_, err := t.pveumRun(ctx, "token verwijderen", pveumTokenRemoveArgv())
	return err
}

// CreateToken: rol add (bestaat hij al: modify), token add, acl modify.
// Het geheim komt alleen uit stdout van token add en staat nooit in een argument of fout.
func (t *RealHostTokens) CreateToken(ctx context.Context) (string, string, error) {
	if t.Run == nil {
		return "", "", errors.New("token aanmaken: geen pveum-uitvoering ingesteld")
	}
	if _, err := t.pveumRun(ctx, "rol aanmaken", pveumRoleArgv("add")); err != nil {
		if _, err2 := t.pveumRun(ctx, "rol bijwerken", pveumRoleArgv("modify")); err2 != nil {
			return "", "", err2
		}
	}
	res, err := t.pveumRun(ctx, "token aanmaken", pveumTokenAddArgv())
	if err != nil {
		return "", "", err
	}
	var out struct {
		Value string `json:"value"`
	}
	if err := json.Unmarshal([]byte(res.Stdout), &out); err != nil {
		return "", "", errors.New("token aanmaken: pveum-antwoord is geen geldige JSON")
	}
	if out.Value == "" {
		return "", "", errors.New("token aanmaken: pveum-antwoord bevat geen geheim")
	}
	if _, err := t.pveumRun(ctx, "rechten koppelen", pveumACLArgv()); err != nil {
		return "", "", err
	}
	return CoreTokenID, out.Value, nil
}
