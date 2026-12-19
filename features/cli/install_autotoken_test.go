package cli

import (
	"bytes"
	"context"
	"encoding/pem"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"fosyxinstaller/features/adapters"
)

const autoSecret = "11111111-2222-3333-4444-geheimtoken"

type autoHarness struct {
	argvs    [][]string
	captured []string
	capSec   string
	runCode  int
	called   int
}

// Hersteld: de nep-randomreader herhaalde elke 8 bytes, dus twee runs kregen dezelfde tokennaam; nu 64 verschillende bytes.
func distinctRand() io.Reader {
	b := make([]byte, 64)
	for i := range b {
		b[i] = byte(i*7 + 1)
	}
	return bytes.NewReader(b)
}

// setupAuto vervangt localHostEnv en runInstallFn en geeft de config en een uitvoerfunctie.
func setupAuto(t *testing.T, root, pveum bool) (*autoHarness, string, func(extra ...string) (int, string, string)) {
	t.Helper()
	t.Setenv("DATA_DIR", t.TempDir())
	t.Setenv("FOSYX_PVE_TOKEN", "")
	t.Setenv(adapters.EnvAdapter, "")
	t.Setenv(adapters.EnvScenario, "")
	h := &autoHarness{}
	der := []byte("abc")
	oldEnv, oldRun := localHostEnv, runInstallFn
	t.Cleanup(func() { localHostEnv, runInstallFn = oldEnv, oldRun })
	localHostEnv = localHost{
		IsRoot: func() bool { return root },
		LookPath: func(string) (string, error) {
			if pveum {
				return "/usr/bin/pveum", nil
			}
			return "", os.ErrNotExist
		},
		Run: func(_ context.Context, argv []string) (adapters.ExecResult, error) {
			h.argvs = append(h.argvs, slices.Clone(argv))
			if slices.Contains(argv, "add") {
				return adapters.ExecResult{Stdout: `{"full-tokenid":"root@pam!x","value":"` + autoSecret + `"}`}, nil
			}
			return adapters.ExecResult{}, nil
		},
		Hostname: func() (string, error) { return "pve1", nil },
		ReadFile: func(string) ([]byte, error) {
			return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), nil
		},
		Dial: func(context.Context, string) ([]byte, error) { return der, nil },
		Rand: distinctRand(),
	}
	runInstallFn = func(_ command, args []string, _ adapters.GlobalOptions, _ io.Reader, secret string, out output) int {
		h.called++
		h.captured, h.capSec = args, secret
		_ = out.text(out.redact.Redact("geheim " + secret + "\n"))
		return h.runCode
	}
	cfg := filepath.Join(t.TempDir(), "install.json")
	if err := os.WriteFile(cfg, []byte(`{"host":"pve1"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	run := func(extra ...string) (int, string, string) {
		var o, e bytes.Buffer
		args := append([]string{"install", "--config", cfg, "--yes"}, extra...)
		code := Run(args, &o, &e, "test")
		return code, o.String(), e.String()
	}
	return h, cfg, run
}

func TestAutoTokenCreatedUsedAndRemovedAfterSuccess(t *testing.T) {
	h, _, run := setupAuto(t, true, true)
	code, o, e := run()
	if code != 0 || len(h.argvs) != 2 {
		t.Fatalf("code=%d argvs=%v err=%s", code, h.argvs, e)
	}
	add, rm := h.argvs[0], h.argvs[1]
	name := add[5]
	want := []string{"pveum", "user", "token", "add", "root@pam", name, "--privsep", "0", "--output-format", "json"}
	if !slices.Equal(add, want) || !strings.HasPrefix(name, "fosyx-installer-") {
		t.Fatalf("add=%v", add)
	}
	if !slices.Equal(rm, []string{"pveum", "user", "token", "remove", "root@pam", name}) {
		t.Fatalf("remove=%v", rm)
	}
	joined := strings.Join(h.captured, " ")
	for _, p := range []string{"--address 127.0.0.1", "--port 8006", "--token-id root@pam!" + name, "--node pve1", "--cert-fingerprint " + fingerprintOfDER([]byte("abc"))} {
		if !strings.Contains(joined, p) {
			t.Errorf("%q ontbreekt in %q", p, joined)
		}
	}
	if h.capSec != autoSecret || strings.Contains(o+e+joined, autoSecret) {
		t.Fatalf("geheim verkeerd gebruikt of zichtbaar: sec=%q o=%q e=%q", h.capSec, o, e)
	}
}

func TestAutoTokenRemovedAfterFailure(t *testing.T) {
	h, _, run := setupAuto(t, true, true)
	h.runCode = 1
	code, o, e := run("--json")
	if code != 1 || len(h.argvs) != 2 || h.argvs[1][3] != "remove" {
		t.Fatalf("code=%d argvs=%v", code, h.argvs)
	}
	if strings.Contains(o+e, autoSecret) {
		t.Fatalf("geheim zichtbaar: %q %q", o, e)
	}
}

func TestAutoTokenResumeUsesNewTokenName(t *testing.T) {
	h, _, run := setupAuto(t, true, true)
	run()
	run("--resume")
	if len(h.argvs) != 4 || h.argvs[0][5] == h.argvs[2][5] || h.argvs[3][5] != h.argvs[2][5] {
		t.Fatalf("argvs=%v", h.argvs)
	}
}

func TestAutoTokenNotUsedWithoutRootOrPveum(t *testing.T) {
	for _, c := range []struct{ root, pveum bool }{{false, true}, {true, false}} {
		h, _, run := setupAuto(t, c.root, c.pveum)
		run()
		if len(h.argvs) != 0 || h.capSec != "" {
			t.Fatalf("root=%v pveum=%v: argvs=%v sec=%q", c.root, c.pveum, h.argvs, h.capSec)
		}
	}
}

func TestAutoTokenNotUsedWhenInputIsExplicit(t *testing.T) {
	for _, extra := range [][]string{{"--token-id", "root@pam!x"}, {"--address", "10.0.0.5"}} {
		h, _, run := setupAuto(t, true, true)
		run(extra...)
		if len(h.argvs) != 0 {
			t.Fatalf("%v: argvs=%v", extra, h.argvs)
		}
	}
	h, _, run := setupAuto(t, true, true)
	t.Setenv("FOSYX_PVE_TOKEN", "eigen-geheim")
	run()
	if len(h.argvs) != 0 {
		t.Fatalf("argvs=%v", h.argvs)
	}
}

func TestAutoTokenEligible(t *testing.T) {
	cfg := []string{"--config", "f", "--yes"}
	cases := []struct {
		name         string
		args         []string
		secret, kind string
		root, pveum  bool
		want         bool
	}{
		{"ok", cfg, "", "", true, true, true},
		{"echt expliciet", cfg, "", "real", true, true, true},
		{"fake", cfg, "", "fake", true, true, false},
		{"geheim", cfg, "x", "", true, true, false},
		{"token-id", append([]string{"--token-id=a"}, cfg...), "", "", true, true, false},
		{"address", append([]string{"--address", "h"}, cfg...), "", "", true, true, false},
		{"geen root", cfg, "", "", false, true, false},
		{"geen pveum", cfg, "", "", true, false, false},
		{"geen invoer", []string{"--yes"}, "", "", true, true, false},
		{"resume", []string{"--resume"}, "", "", true, true, true},
	}
	for _, c := range cases {
		if got := autoTokenEligible(c.args, c.secret, c.kind, c.root, c.pveum); got != c.want {
			t.Errorf("%s: got %v", c.name, got)
		}
	}
}

func TestParseAutoTokenSecret(t *testing.T) {
	got, err := parseAutoTokenSecret(`{"full-tokenid":"root@pam!n","info":{"privsep":"0"},"value":"abc-123"}`)
	if err != nil || got != "abc-123" {
		t.Fatalf("got %q %v", got, err)
	}
	for _, bad := range []string{"", "geen json SECRETWAARDE", `{"value":""}`} {
		if _, err := parseAutoTokenSecret(bad); err == nil || strings.Contains(err.Error(), "SECRETWAARDE") {
			t.Errorf("%q: err=%v", bad, err)
		}
	}
}

func TestFingerprints(t *testing.T) {
	want := "BA:78:16:BF:8F:01:CF:EA:41:41:40:DE:5D:AE:22:23:B0:03:61:A3:96:17:7A:9C:B4:10:FF:61:F2:00:15:AD"
	if got := fingerprintOfDER([]byte("abc")); got != want {
		t.Fatalf("got %s", got)
	}
	p := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: []byte("abc")})
	if got, err := certFingerprintFromPEM(p); err != nil || got != want {
		t.Fatalf("pem: %s %v", got, err)
	}
	if _, err := certFingerprintFromPEM([]byte("niets")); err == nil {
		t.Fatal("fout verwacht")
	}
}
