package adapters

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
)

type fakeSource struct {
	rels  []Release
	err   error
	files map[string][]byte
}

func (f *fakeSource) List(ctx context.Context) ([]Release, error) { return f.rels, f.err }
func (f *fakeSource) Download(ctx context.Context, url string) ([]byte, error) {
	b, ok := f.files[url]
	if !ok {
		return nil, errors.New("404")
	}
	return b, nil
}

func sumOf(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

func TestPickRelease(t *testing.T) {
	rels := []Release{{Tag: "v0.2.0"}, {Tag: "v0.1.0"}}
	if r, err := PickRelease(rels, ""); err != nil || r.Tag != "v0.2.0" {
		t.Errorf("nieuwste: %v %v", r, err)
	}
	if r, err := PickRelease(rels, "v0.1.0"); err != nil || r.Tag != "v0.1.0" {
		t.Errorf("gekozen: %v %v", r, err)
	}
	_, err := PickRelease(rels, "v9.9.9")
	if err == nil || !strings.Contains(err.Error(), "v9.9.9") || !strings.Contains(err.Error(), "v0.1.0") || !strings.Contains(err.Error(), "v0.2.0") {
		t.Errorf("onbekende versie: %v", err)
	}
	_, err = PickRelease(nil, "")
	if err == nil || !strings.Contains(err.Error(), "bundle") {
		t.Errorf("geen releases: %v", err)
	}
}

func TestParseAndVerifySHA256(t *testing.T) {
	data := []byte("pakket")
	sum := sumOf(data)
	for _, text := range []string{sum, sum + "  " + CoreAssetTar + "\n", "  " + sum + "\n"} {
		if got, err := VerifySHA256(data, text); err != nil || got != sum {
			t.Errorf("%q: %v %v", text, got, err)
		}
	}
	bad := strings.Repeat("a", 64)
	_, err := VerifySHA256(data, bad)
	if err == nil || !strings.Contains(err.Error(), bad) || !strings.Contains(err.Error(), sum) {
		t.Errorf("verschil moet verwacht en gevonden noemen: %v", err)
	}
	if _, err := ParseSHA256File("geen hash"); err == nil {
		t.Error("ongeldig bestand moet falen")
	}
}

func TestFetchCore(t *testing.T) {
	tar := []byte("tar-inhoud")
	src := &fakeSource{
		rels:  []Release{{Tag: "v0.1.0", TarURL: "t", SumURL: "s"}},
		files: map[string][]byte{"t": tar, "s": []byte(sumOf(tar) + "  " + CoreAssetTar)},
	}
	art, err := FetchCore(context.Background(), src, "")
	if err != nil || art.Version != "v0.1.0" || !bytes.Equal(art.Tarball, tar) || art.SHA256 != sumOf(tar) {
		t.Fatalf("art %+v err %v", art, err)
	}
	src.files["s"] = []byte(strings.Repeat("b", 64))
	if _, err := FetchCore(context.Background(), src, "v0.1.0"); err == nil || !strings.Contains(err.Error(), "verwacht") {
		t.Errorf("sha-verschil: %v", err)
	}
	src.err = errors.New("dial tcp: onbereikbaar")
	_, err = FetchCore(context.Background(), src, "")
	if err == nil || !strings.Contains(err.Error(), "--offline --bundle") {
		t.Errorf("onbereikbaar: %v", err)
	}
}

func TestBuildCoreEnv(t *testing.T) {
	e := CoreEnv{Port: 8080, JWTSecret: "js", DBDSN: "postgres://u:p@h/db", AdminUser: "admin", AdminPassword: "a=b c$d'\"\\"}
	out := BuildCoreEnv(e)
	for _, want := range []string{"PORT=8080\n", "JWT_SECRET=js\n", "DB_DSN=postgres://u:p@h/db\n", "BOOTSTRAP_ADMIN_USER=admin\n", "BOOTSTRAP_ADMIN_PASSWORD=a=b c$d'\"\\\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("mist %q in %q", want, out)
		}
	}
	for _, no := range []string{"TEST_MODE", "TEST_ACCOUNTS", "TEST_PROXMOX"} {
		if strings.Contains(out, no) {
			t.Errorf("%s hoort er niet in", no)
		}
	}
}

func TestValidateCoreEnv(t *testing.T) {
	ok := CoreEnv{Port: 8080, JWTSecret: "j", DBDSN: "d", AdminUser: "a", AdminPassword: "secret-pw"}
	if err := ValidateCoreEnv(ok); err != nil {
		t.Fatal(err)
	}
	bad := ok
	bad.AdminPassword = "geheim\nregel"
	if err := ValidateCoreEnv(bad); err == nil || strings.Contains(err.Error(), "geheim") {
		t.Errorf("newline moet falen zonder de waarde te noemen: %v", err)
	}
	bad = ok
	bad.Port = 0
	if ValidateCoreEnv(bad) == nil {
		t.Error("poort 0")
	}
	bad = ok
	bad.JWTSecret = ""
	if ValidateCoreEnv(bad) == nil {
		t.Error("leeg geheim")
	}
}

func TestNewJWTSecret(t *testing.T) {
	s, err := NewJWTSecret(bytes.NewReader(bytes.Repeat([]byte{1}, 32)))
	if err != nil || s != strings.Repeat("01", 32) {
		t.Errorf("%q %v", s, err)
	}
	if _, err := NewJWTSecret(bytes.NewReader([]byte{1})); err == nil {
		t.Error("te weinig bytes moet falen")
	}
}
