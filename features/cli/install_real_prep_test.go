package cli

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"fosyxinstaller/features/adapters"
	"fosyxinstaller/features/bundle"
)

// githubStub bootst de GitHub-API na met de gegeven tags (nieuwste eerst) en onthoudt alle aanroepen.
func githubStub(t *testing.T, tags ...string) (*httptest.Server, func() []string) {
	t.Helper()
	var mu sync.Mutex
	var paths []string
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		paths = append(paths, r.URL.Path)
		mu.Unlock()
		if r.URL.Path == "/releases" {
			var rels []map[string]any
			for _, tag := range tags {
				rels = append(rels, map[string]any{"tag_name": tag, "assets": []map[string]string{
					{"name": adapters.CoreAssetTar, "browser_download_url": srv.URL + "/dl/" + tag + "/tar"},
					{"name": adapters.CoreAssetSum, "browser_download_url": srv.URL + "/dl/" + tag + "/sum"},
				}})
			}
			_ = json.NewEncoder(w).Encode(rels)
			return
		}
		parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/dl/"), "/")
		body := []byte("core-" + parts[0])
		if parts[1] == "sum" {
			s := sha256.Sum256(body)
			_, _ = w.Write([]byte(hex.EncodeToString(s[:]) + "  " + adapters.CoreAssetTar))
			return
		}
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv, func() []string { mu.Lock(); defer mu.Unlock(); return append([]string(nil), paths...) }
}

type noNetSource struct{ t *testing.T }

func (n noNetSource) List(context.Context) ([]adapters.Release, error) {
	n.t.Fatal("offline installatie mag GitHub niet aanroepen")
	return nil, nil
}
func (n noNetSource) Download(context.Context, string) ([]byte, error) {
	n.t.Fatal("offline installatie mag niets downloaden")
	return nil, nil
}

func TestResolveArtifactsPicksExactlyTheChosenVersion(t *testing.T) {
	srv, calls := githubStub(t, "v0.2.0", "v0.1.0")
	art, err := resolveArtifacts(context.Background(), adapters.NewGitHubReleases(srv.URL), "v0.1.0", "")
	if err != nil || art.Core.Version != "v0.1.0" || string(art.Core.Tarball) != "core-v0.1.0" {
		t.Fatalf("art=%+v err=%v", art.Core.Version, err)
	}
	for _, p := range calls() {
		if strings.Contains(p, "v0.2.0") {
			t.Fatalf("verkeerde versie aangeraakt: %s", p)
		}
	}
	newest, err := resolveArtifacts(context.Background(), adapters.NewGitHubReleases(srv.URL), "", "")
	if err != nil || newest.Core.Version != "v0.2.0" {
		t.Fatalf("zonder versie hoort de nieuwste: %v %v", newest.Core.Version, err)
	}
}

func TestResolveArtifactsUnknownVersionListsAvailableAndDownloadsNothing(t *testing.T) {
	srv, calls := githubStub(t, "v0.2.0", "v0.1.0")
	_, err := resolveArtifacts(context.Background(), adapters.NewGitHubReleases(srv.URL), "v9.9.9", "")
	if err == nil || !strings.Contains(err.Error(), "v0.2.0") || !strings.Contains(err.Error(), "v0.1.0") {
		t.Fatalf("fout moet de beschikbare versies noemen: %v", err)
	}
	for _, p := range calls() {
		if strings.HasPrefix(p, "/dl/") {
			t.Fatalf("er is gedownload: %s", p)
		}
	}
}

func writeTestBundle(t *testing.T) (string, []byte, []byte) {
	t.Helper()
	core, dbm := []byte("core-uit-bundel"), []byte("yb-uit-bundel")
	data, err := bundle.MakeBundle([]bundle.PackFile{
		{Soort: bundle.KindTemplate, Pad: "t.tar.zst", Data: []byte("t")},
		{Soort: bundle.KindCore, Pad: "core.tar.gz", Data: core},
		{Soort: bundle.KindDBM, Pad: "yb.tar.gz", Data: dbm},
	})
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "b.tar")
	if err := os.WriteFile(p, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return p, core, dbm
}

func TestResolveArtifactsOfflineUsesBundleWithoutNetwork(t *testing.T) {
	p, core, dbm := writeTestBundle(t)
	art, err := resolveArtifacts(context.Background(), noNetSource{t}, "", p)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(core)
	if string(art.Core.Tarball) != string(core) || string(art.DBM) != string(dbm) || art.Core.SHA256 != hex.EncodeToString(sum[:]) {
		t.Fatalf("artefacten komen niet uit de bundel: %+v", art.Core.Version)
	}
}

func TestResolveArtifactsDamagedBundleFails(t *testing.T) {
	p := filepath.Join(t.TempDir(), "kapot.tar")
	_ = os.WriteFile(p, []byte("geen tar"), 0o600)
	if _, err := resolveArtifacts(context.Background(), noNetSource{t}, "", p); err == nil {
		t.Fatal("beschadigde bundel moet falen")
	}
}

func TestCoreVersionFlagWinsOverFileAndDefaultsToNewest(t *testing.T) {
	file := installConfig{Core: coreFor("v0.1.0")}
	if got := coreVersionOf(withCoreVersion(file, "v0.2.0")); got != "v0.2.0" {
		t.Fatalf("vlag moet winnen, kreeg %q", got)
	}
	if got := coreVersionOf(withCoreVersion(file, "")); got != "v0.1.0" {
		t.Fatalf("bestand geldt zonder vlag, kreeg %q", got)
	}
	if got := coreVersionOf(withCoreVersion(installConfig{}, "")); got != "" {
		t.Fatalf("zonder keuze hoort leeg (nieuwste), kreeg %q", got)
	}
}

func TestDecodeConfigAcceptsCoreVersion(t *testing.T) {
	cfg, issue := decodeInstallConfig([]byte(`{"host":"h","core":{"version":"v0.1.0"}}`))
	if issue != nil || coreVersionOf(cfg) != "v0.1.0" {
		t.Fatalf("issue=%v cfg=%+v", issue, cfg)
	}
}

type writeCountPM struct {
	adapters.ProxmoxClient
	writes int
}

func (w *writeCountPM) Version(context.Context) (string, error)       { return "8.2.4", nil }
func (w *writeCountPM) Permissions(context.Context) ([]string, error) { return nil, nil }
func (w *writeCountPM) Storages(context.Context) ([]adapters.Storage, error) {
	return nil, nil
}
func (w *writeCountPM) Bridges(context.Context) ([]adapters.Bridge, error) { return nil, nil }
func (w *writeCountPM) CreateLXC(context.Context, adapters.LXCSpec) error  { w.writes++; return nil }
func (w *writeCountPM) StartLXC(context.Context, int) error                { w.writes++; return nil }
func (w *writeCountPM) ExecInLXC(context.Context, int, []string) (adapters.ExecResult, error) {
	w.writes++
	return adapters.ExecResult{}, nil
}

func TestPreflightHostRefusesWithoutAnyWrite(t *testing.T) {
	pm := &writeCountPM{}
	if err := preflightHost(context.Background(), pm, "pve1"); err == nil {
		t.Fatal("host zonder rechten/opslag moet geweigerd worden")
	}
	if pm.writes != 0 {
		t.Fatalf("controle vooraf deed %d schrijfaanroepen", pm.writes)
	}
}

func TestWizardVersionsListsNewestFirstAndSkipsOnFake(t *testing.T) {
	srv, _ := githubStub(t, "v0.3.0", "v0.2.0", "v0.1.0")
	opts := adapters.GlobalOptions{Adapter: adapters.AdapterFake}
	t.Setenv("FOSYX_GITHUB_API", "")
	if got := wizardVersions(context.Background(), opts); got != nil {
		t.Fatalf("nep-adapter zonder GitHub-API toont geen lijst: %v", got)
	}
	t.Setenv("FOSYX_GITHUB_API", srv.URL)
	got := wizardVersions(context.Background(), opts)
	if strings.Join(got, ",") != "v0.3.0,v0.2.0,v0.1.0" {
		t.Fatalf("versies = %v", got)
	}
}

func TestWizardConfigKeepsChosenVersion(t *testing.T) {
	cfg := wizardConfig(wizardAnswers{Host: "h", CoreVersion: "v0.2.0"})
	if coreVersionOf(cfg) != "v0.2.0" {
		t.Fatalf("gekozen versie ontbreekt in de config: %+v", cfg.Core)
	}
	if wizardConfig(wizardAnswers{Host: "h"}).Core != nil {
		t.Fatal("zonder keuze geen core-veld")
	}
}
