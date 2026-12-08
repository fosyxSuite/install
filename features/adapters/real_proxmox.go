package adapters

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

// RealProxmox praat met de Proxmox API (/api2/json) met een API-token.
// Het commando in een container loopt via SSH (`pct exec`).
type RealProxmox struct {
	BaseURL         string // bv. https://pve.example:8006
	Node            string
	TokenID         string
	Secret          string
	CertFingerprint string // optioneel; SHA-256 hex van het servercertificaat
	HTTP            *http.Client
	SSH             SSHClient // verbonden SSH naar de host, voor ExecInLXC
}

// NewRealProxmox maakt de echte client.
func NewRealProxmox(baseURL, node, tokenID, secret, certFP string, ssh SSHClient) *RealProxmox {
	return &RealProxmox{BaseURL: strings.TrimRight(baseURL, "/"), Node: node, TokenID: tokenID,
		Secret: secret, CertFingerprint: certFP, SSH: ssh,
		HTTP: &http.Client{Timeout: 30 * time.Second}}
}

func normalizeFP(s string) string {
	return strings.ToLower(strings.ReplaceAll(s, ":", ""))
}

// pinnedTransport maakt een transport dat alleen het certificaat met de
// gegeven SHA-256-vingerafdruk (hex) accepteert.
func pinnedTransport(fp string) *http.Transport {
	want := normalizeFP(fp)
	return &http.Transport{TLSClientConfig: &tls.Config{
		InsecureSkipVerify: true, // controle gebeurt in VerifyPeerCertificate
		VerifyPeerCertificate: func(raw [][]byte, _ [][]*x509.Certificate) error {
			if len(raw) == 0 {
				return fmt.Errorf("server stuurde geen certificaat")
			}
			sum := sha256.Sum256(raw[0])
			if hex.EncodeToString(sum[:]) != want {
				return fmt.Errorf("certificaat komt niet overeen met de opgegeven vingerafdruk")
			}
			return nil
		},
	}}
}

// do roept de Proxmox API aan: URL = BaseURL + "/api2/json" + path (path mag
// een query bevatten). Zet header Authorization = AuthHeader(TokenID, Secret).
// Bij POST/PUT met form != nil gaat form als application/x-www-form-urlencoded
// in de body. Is CertFingerprint gezet, vervang dan HTTP.Transport door een
// transport met InsecureSkipVerify=true en een VerifyPeerCertificate die de
// SHA-256 (hex, hoofdletters en dubbele punten genegeerd) van het eerste
// certificaat vergelijkt; anders gewone certificaatcontrole. Een status buiten
// 2xx geeft een fout met de statuscode en de eerste 200 tekens van de body
// (het geheim komt nooit in de fout). Is out niet nil, dan wordt de JSON-body
// erin gedecodeerd.
func (p *RealProxmox) do(ctx context.Context, method, path string, form url.Values, out any) error {
	var body io.Reader
	if form != nil && (method == http.MethodPost || method == http.MethodPut) {
		body = strings.NewReader(form.Encode())
	}
	req, err := http.NewRequestWithContext(ctx, method, p.BaseURL+"/api2/json"+path, body)
	if err != nil {
		return fmt.Errorf("ongeldig verzoek %s %s: %v", method, path, err)
	}
	req.Header.Set("Authorization", AuthHeader(p.TokenID, p.Secret))
	if body != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if p.HTTP == nil {
		p.HTTP = &http.Client{Timeout: 30 * time.Second}
	}
	if p.CertFingerprint != "" {
		p.HTTP.Transport = pinnedTransport(p.CertFingerprint)
	}
	resp, err := p.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("Proxmox API %s %s mislukt: %s", method, path, strings.ReplaceAll(err.Error(), p.Secret, "***"))
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return fmt.Errorf("Proxmox API %s %s: lezen mislukt: %v", method, path, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		msg := strings.TrimSpace(string(data))
		if len(msg) > 200 {
			msg = msg[:200]
		}
		if p.Secret != "" {
			msg = strings.ReplaceAll(msg, p.Secret, "***")
		}
		return fmt.Errorf("Proxmox API %s %s: status %d: %s", method, path, resp.StatusCode, msg)
	}
	if out != nil {
		if err := json.Unmarshal(data, out); err != nil {
			return fmt.Errorf("Proxmox API %s %s: ongeldig antwoord: %v", method, path, err)
		}
	}
	return nil
}

func (p *RealProxmox) Version(ctx context.Context) (string, error) {
	var out struct {
		Data struct {
			Version string `json:"version"`
		} `json:"data"`
	}
	if err := p.do(ctx, http.MethodGet, "/version", nil, &out); err != nil {
		return "", err
	}
	return out.Data.Version, nil
}

func (p *RealProxmox) Permissions(ctx context.Context) ([]string, error) {
	var out struct {
		Data map[string]map[string]int `json:"data"`
	}
	if err := p.do(ctx, http.MethodGet, "/access/permissions", nil, &out); err != nil {
		return nil, err
	}
	privs := []string{}
	for name := range out.Data["/"] {
		privs = append(privs, name)
	}
	sort.Strings(privs)
	return privs, nil
}

func (p *RealProxmox) Storages(ctx context.Context) ([]Storage, error) {
	var out struct {
		Data []struct {
			Storage string `json:"storage"`
			Type    string `json:"type"`
			Content string `json:"content"`
			Avail   int64  `json:"avail"`
			Active  int    `json:"active"`
		} `json:"data"`
	}
	if err := p.do(ctx, http.MethodGet, fmt.Sprintf("/nodes/%s/storage", p.Node), nil, &out); err != nil {
		return nil, err
	}
	res := make([]Storage, 0, len(out.Data))
	for _, d := range out.Data {
		res = append(res, Storage{Name: d.Storage, Type: d.Type, Content: strings.Split(d.Content, ","),
			FreeBytes: d.Avail, Active: d.Active == 1})
	}
	return res, nil
}

func (p *RealProxmox) Bridges(ctx context.Context) ([]Bridge, error) {
	var out struct {
		Data []struct {
			Iface string `json:"iface"`
			CIDR  string `json:"cidr"`
		} `json:"data"`
	}
	if err := p.do(ctx, http.MethodGet, fmt.Sprintf("/nodes/%s/network?type=bridge", p.Node), nil, &out); err != nil {
		return nil, err
	}
	res := make([]Bridge, 0, len(out.Data))
	for _, d := range out.Data {
		res = append(res, Bridge{Name: d.Iface, Address: d.CIDR})
	}
	return res, nil
}

func (p *RealProxmox) CreateLXC(ctx context.Context, spec LXCSpec) error {
	form := url.Values{}
	form.Set("vmid", strconv.Itoa(spec.VMID))
	form.Set("hostname", spec.Hostname)
	form.Set("ostemplate", spec.Template)
	form.Set("storage", spec.Storage)
	form.Set("cores", strconv.Itoa(spec.Cores))
	form.Set("memory", strconv.Itoa(spec.MemoryMB))
	form.Set("rootfs", fmt.Sprintf("%s:%d", spec.Storage, spec.DiskGB))
	form.Set("net0", fmt.Sprintf("name=eth0,bridge=%s,ip=%s", spec.Bridge, spec.IPConfig))
	form.Set("unprivileged", "1")
	return p.do(ctx, http.MethodPost, fmt.Sprintf("/nodes/%s/lxc", p.Node), form, nil)
}

func (p *RealProxmox) StartLXC(ctx context.Context, vmid int) error {
	return p.do(ctx, http.MethodPost, fmt.Sprintf("/nodes/%s/lxc/%d/status/start", p.Node, vmid), url.Values{}, nil)
}

func (p *RealProxmox) StopLXC(ctx context.Context, vmid int) error {
	return p.do(ctx, http.MethodPost, fmt.Sprintf("/nodes/%s/lxc/%d/status/stop", p.Node, vmid), url.Values{}, nil)
}

func (p *RealProxmox) DeleteLXC(ctx context.Context, vmid int) error {
	return p.do(ctx, http.MethodDelete, fmt.Sprintf("/nodes/%s/lxc/%d", p.Node, vmid), nil, nil)
}

func (p *RealProxmox) ExecInLXC(ctx context.Context, vmid int, cmd []string) (ExecResult, error) {
	if p.SSH == nil {
		return ExecResult{}, fmt.Errorf("commando in container uitvoeren vraagt een SSH-verbinding met de host")
	}
	parts := []string{"pct", "exec", strconv.Itoa(vmid), "--"}
	for _, c := range cmd {
		parts = append(parts, shellQuote(c))
	}
	return p.SSH.Run(ctx, strings.Join(parts, " "))
}

// shellQuote zet s tussen enkele aanhalingstekens voor een POSIX-shell.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
