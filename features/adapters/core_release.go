package adapters

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Namen van de assets in elke Core-release.
const (
	CoreAssetTar = "fosyx-platform-linux-amd64.tar.gz"
	CoreAssetSum = "fosyx-platform-linux-amd64.tar.gz.sha256"
	// CoreAPIBase is de GitHub-API van de openbare Core-repository (zonder token).
	CoreAPIBase = "https://api.github.com/repos/fosyxSuite/core"
)

// Release is één GitHub-release van Core met de URL's van de twee assets.
type Release struct {
	Tag    string // bv. "v0.1.0"
	TarURL string // browser_download_url van CoreAssetTar
	SumURL string // browser_download_url van CoreAssetSum
}

// ReleaseSource levert releases en bestanden; GitHubReleases is de echte, tests gebruiken een nep.
type ReleaseSource interface {
	// List geeft alle releases, nieuwste eerst. Concepten en pre-releases worden overgeslagen.
	List(ctx context.Context) ([]Release, error)
	// Download haalt een URL op (maximaal 200 MB).
	Download(ctx context.Context, url string) ([]byte, error)
}

// GitHubReleases leest de releases via de GitHub-API (GET {APIBase}/releases).
type GitHubReleases struct {
	APIBase string
	Client  *http.Client
}

// NewGitHubReleases maakt een bron; leeg apiBase betekent CoreAPIBase. Client krijgt 30 s time-out.
func NewGitHubReleases(apiBase string) *GitHubReleases {
	if apiBase == "" {
		apiBase = CoreAPIBase
	}
	return &GitHubReleases{
		APIBase: apiBase,
		Client:  &http.Client{Timeout: 30 * time.Second},
	}
}

// List doet GET {APIBase}/releases (Accept: application/vnd.github+json, geen token), parseert
// de JSON (tag_name, draft, prerelease, assets[].name en browser_download_url) en geeft alleen
// releases die BEIDE assets (CoreAssetTar en CoreAssetSum) hebben. Een niet-200 of netwerkfout
// geeft een fout; fout bevat nooit een token.
func (g *GitHubReleases) List(ctx context.Context) ([]Release, error) {
	type apiAsset struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
	}
	type apiRelease struct {
		TagName    string     `json:"tag_name"`
		Draft      bool       `json:"draft"`
		Prerelease bool       `json:"prerelease"`
		Assets     []apiAsset `json:"assets"`
	}

	client := g.Client
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, g.APIBase+"/releases", nil)
	if err != nil {
		return nil, fmt.Errorf("releases ophalen: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("releases ophalen: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("releases ophalen: HTTP %d", resp.StatusCode)
	}

	var raw []apiRelease
	if err := json.NewDecoder(io.LimitReader(resp.Body, 10<<20)).Decode(&raw); err != nil {
		return nil, fmt.Errorf("releases parseren: %w", err)
	}

	var out []Release
	for _, r := range raw {
		if r.Draft || r.Prerelease {
			continue
		}
		rel := Release{Tag: r.TagName}
		var hasTar, hasSum bool
		for _, a := range r.Assets {
			switch a.Name {
			case CoreAssetTar:
				rel.TarURL = a.BrowserDownloadURL
				hasTar = true
			case CoreAssetSum:
				rel.SumURL = a.BrowserDownloadURL
				hasSum = true
			}
		}
		if hasTar && hasSum {
			out = append(out, rel)
		}
	}
	return out, nil
}

// Download doet GET op de URL (redirects volgen) en geeft de bytes; niet-200 is een fout.
func (g *GitHubReleases) Download(ctx context.Context, url string) ([]byte, error) {
	const maxBytes = 200 << 20 // maximaal 200 MB (zie ReleaseSource)

	client := g.Client
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("download: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("download: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download: HTTP %d", resp.StatusCode)
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("download lezen: %w", err)
	}
	if len(data) > maxBytes {
		return nil, fmt.Errorf("download: bestand is groter dan 200 MB")
	}
	return data, nil
}

// CoreArtifact is het geverifieerde Core-pakket, klaar om in de container te plaatsen.
type CoreArtifact struct {
	Version string
	Tarball []byte
	SHA256  string // gevonden hash (hex)
}

// PickRelease kiest de release met Tag == want; leeg want = de eerste (nieuwste).
// Geen releases: fout "er is geen release beschikbaar" (noemt dat een offline-bundel kan:
// --offline --bundle). Onbekende versie: fout die de gevraagde versie noemt en alle
// beschikbare tags opsomt (kommagescheiden).
func PickRelease(rels []Release, want string) (Release, error) {
	if len(rels) == 0 {
		return Release{}, fmt.Errorf("er is geen release beschikbaar (gebruik een offline-bundel: --offline --bundle)")
	}
	if want == "" {
		return rels[0], nil
	}
	tags := make([]string, 0, len(rels))
	for _, r := range rels {
		if r.Tag == want {
			return r, nil
		}
		tags = append(tags, r.Tag)
	}
	return Release{}, fmt.Errorf("onbekende versie %q; beschikbaar: %s", want, strings.Join(tags, ", "))
}

// ParseSHA256File haalt de hex-hash (64 tekens, kleine letters) uit de inhoud van een
// .sha256-bestand: formaat "<hex>  <bestandsnaam>" of alleen "<hex>", met witruimte eromheen.
// Fout als er geen geldige hash staat.
func ParseSHA256File(text string) (string, error) {
	fields := strings.Fields(text)
	if len(fields) == 0 {
		return "", fmt.Errorf("geen sha256-hash gevonden")
	}
	hash := fields[0]
	if len(hash) != 64 {
		return "", fmt.Errorf("ongeldige sha256-hash (%d tekens): %q", len(hash), hash)
	}
	for _, c := range hash {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return "", fmt.Errorf("ongeldige sha256-hash: %q", hash)
		}
	}
	return hash, nil
}

// VerifySHA256 berekent de SHA-256 van data en vergelijkt met de hash uit sumText.
// Bij een verschil: fout met de tekst "sha256 klopt niet: verwacht <x>, gevonden <y>".
// Geeft de gevonden hash terug.
func VerifySHA256(data []byte, sumText string) (string, error) {
	want, err := ParseSHA256File(sumText)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	got := hex.EncodeToString(sum[:])
	if got != want {
		return got, fmt.Errorf("sha256 klopt niet: verwacht %s, gevonden %s", want, got)
	}
	return got, nil
}

// FetchCore kiest de release (PickRelease), downloadt tar en sha256-bestand en verifieert
// (VerifySHA256). Doet NIETS op de host; faalt GitHub (List geeft fout), dan is de fout
// "geen release beschikbaar of bereikbaar: <oorzaak>; een offline-bundel kan met
// --offline --bundle".
func FetchCore(ctx context.Context, src ReleaseSource, want string) (CoreArtifact, error) {
	rels, err := src.List(ctx)
	if err != nil {
		return CoreArtifact{}, fmt.Errorf("geen release beschikbaar of bereikbaar: %v; een offline-bundel kan met --offline --bundle", err)
	}
	rel, err := PickRelease(rels, want)
	if err != nil {
		return CoreArtifact{}, err
	}
	tarball, err := src.Download(ctx, rel.TarURL)
	if err != nil {
		return CoreArtifact{}, fmt.Errorf("geen release beschikbaar of bereikbaar: %v; een offline-bundel kan met --offline --bundle", err)
	}
	sumData, err := src.Download(ctx, rel.SumURL)
	if err != nil {
		return CoreArtifact{}, fmt.Errorf("geen release beschikbaar of bereikbaar: %v; een offline-bundel kan met --offline --bundle", err)
	}
	sum, err := VerifySHA256(tarball, string(sumData))
	if err != nil {
		return CoreArtifact{}, err
	}
	return CoreArtifact{Version: rel.Tag, Tarball: tarball, SHA256: sum}, nil
}

// CoreEnv zijn de instellingen die Core bij het starten leest.
type CoreEnv struct {
	Port          int    // standaard 8080
	JWTSecret     string // willekeurig, per installatie
	DBDSN         string // postgres://-URL
	AdminUser     string
	AdminPassword string
}

// BuildCoreEnv geeft de inhoud van het env-bestand: regels KEY=waarde voor PORT, JWT_SECRET,
// DB_DSN, BOOTSTRAP_ADMIN_USER en BOOTSTRAP_ADMIN_PASSWORD (waarde letterlijk, zonder
// aanhalingstekens; een waarde met newline is een fout in ValidateCoreEnv). TEST_MODE,
// TEST_ACCOUNTS en TEST_PROXMOX_* worden NOOIT gezet.
func BuildCoreEnv(e CoreEnv) string {
	var b strings.Builder
	b.WriteString("PORT=" + strconv.Itoa(e.Port) + "\n")
	b.WriteString("JWT_SECRET=" + e.JWTSecret + "\n")
	b.WriteString("DB_DSN=" + e.DBDSN + "\n")
	b.WriteString("BOOTSTRAP_ADMIN_USER=" + e.AdminUser + "\n")
	b.WriteString("BOOTSTRAP_ADMIN_PASSWORD=" + e.AdminPassword + "\n")
	return b.String()
}

// ValidateCoreEnv weigert lege JWTSecret/DBDSN/AdminUser/AdminPassword, een poort buiten
// 1-65535 en waarden met een newline. Fouten noemen het veld, nooit de waarde.
func ValidateCoreEnv(e CoreEnv) error {
	if e.Port < 1 || e.Port > 65535 {
		return fmt.Errorf("Port buiten 1-65535")
	}
	fields := []struct {
		name  string
		value string
	}{
		{"JWTSecret", e.JWTSecret},
		{"DBDSN", e.DBDSN},
		{"AdminUser", e.AdminUser},
		{"AdminPassword", e.AdminPassword},
	}
	for _, f := range fields {
		if f.value == "" {
			return fmt.Errorf("%s is leeg", f.name)
		}
		if strings.ContainsAny(f.value, "\r\n") {
			return fmt.Errorf("%s bevat een newline", f.name)
		}
	}
	return nil
}

// NewJWTSecret geeft 32 willekeurige bytes uit r als hex (64 tekens); r is crypto/rand.Reader in productie.
func NewJWTSecret(r io.Reader) (string, error) {
	buf := make([]byte, 32)
	if _, err := io.ReadFull(r, buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
