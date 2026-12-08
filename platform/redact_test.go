package platform

import (
	"bytes"
	"strings"
	"testing"
)

func TestRedactText(t *testing.T) {
	cases := []struct {
		name    string
		text    string
		secrets []string
		want    string
	}{
		{"bekend geheim", "de sleutel is hunter2 ok", []string{"hunter2"}, "de sleutel is *** ok"},
		{"meerdere voorkomens", "a-xyz-b-xyz", []string{"xyz"}, "a-***-b-***"},
		{"langste eerst", "abcdef", []string{"abc", "abcdef"}, "***"},
		{"leeg geheim genegeerd", "tekst", []string{""}, "tekst"},
		{"zonder geheimen ongewijzigd", "gewone tekst", []string{"geheim"}, "gewone tekst"},
		{"geen geheimen", "gewone tekst", nil, "gewone tekst"},
	}
	for _, c := range cases {
		if got := RedactText(c.text, c.secrets); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestRedactTextKeepsInput(t *testing.T) {
	s := []string{"a", "abc"}
	RedactText("abc", s)
	if s[0] != "a" || s[1] != "abc" {
		t.Errorf("invoer gewijzigd: %v", s)
	}
}

func TestMaskPatterns(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"password", "login password=abc123 klaar", "login password=*** klaar"},
		{"token", "url?token=abc&x=1", "url?token=***&x=1"},
		{"hoofdletters", "PASSWORD=abc", "PASSWORD=***"},
		{"bearer", "Authorization: Bearer xyz", "Authorization: Bearer ***"},
		{"geen patroon", "gewone tekst zonder geheimen", "gewone tekst zonder geheimen"},
		{"pem", "a\n-----BEGIN RSA PRIVATE KEY-----\nMIIB\nxyz\n-----END RSA PRIVATE KEY-----\nb", "a\n***\nb"},
		{"pem zonder soort", "-----BEGIN PRIVATE KEY-----\nAAA\n-----END PRIVATE KEY-----", "***"},
		{"pem zonder einde", "x\n-----BEGIN OPENSSH PRIVATE KEY-----\nAAA", "x\n***"},
	}
	for _, c := range cases {
		got := MaskPatterns(c.in)
		if got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestSafePrefix(t *testing.T) {
	begin := "-----BEGIN RSA PRIVATE KEY-----\n"
	end := "-----END RSA PRIVATE KEY-----\n"
	cases := []struct {
		name string
		buf  string
		want int
	}{
		{"leeg", "", 0},
		{"geen regeleinde", "abc", 0},
		{"tot laatste regeleinde", "ab\ncd", 3},
		{"open pem", "x\n" + begin + "AAA\n", 2},
		{"open pem aan begin", begin + "AAA\n", 0},
		{"gesloten pem", begin + "AAA\n" + end + "rest", len(begin + "AAA\n" + end)},
	}
	for _, c := range cases {
		if got := safePrefix(c.buf); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}
}

func TestRedactorAdd(t *testing.T) {
	r := NewRedactor("a", "", "a")
	r.Add("b")
	if got := r.Secrets(); len(got) != 2 {
		t.Fatalf("secrets = %v", got)
	}
	if got := r.Redact("a b c password=zz"); got != "*** *** c password=***" {
		t.Errorf("got %q", got)
	}
}

func TestRedactWriterSplitSecret(t *testing.T) {
	var buf bytes.Buffer
	rw := NewRedactWriter(&buf, NewRedactor("supersecret"))
	if n, err := rw.Write([]byte("het geheim: super")); err != nil || n != 17 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	if strings.Contains(buf.String(), "super") {
		t.Fatalf("lek na eerste write: %q", buf.String())
	}
	rw.Write([]byte("secret en verder\nvolgende regel"))
	rw.Close()
	if strings.Contains(buf.String(), "supersecret") {
		t.Errorf("lek: %q", buf.String())
	}
	if want := "het geheim: *** en verder\nvolgende regel"; buf.String() != want {
		t.Errorf("got %q, want %q", buf.String(), want)
	}
}

func TestRedactWriterPEMAcrossWrites(t *testing.T) {
	var buf bytes.Buffer
	rw := NewRedactWriter(&buf, NewRedactor())
	rw.Write([]byte("start\n-----BEGIN RSA PRIVATE KEY-----\nMIIBsecretbody\n"))
	if strings.Contains(buf.String(), "secretbody") || strings.Contains(buf.String(), "BEGIN") {
		t.Fatalf("lek: %q", buf.String())
	}
	rw.Write([]byte("-----END RSA PRIVATE KEY-----\neinde\n"))
	rw.Close()
	if want := "start\n***\neinde\n"; buf.String() != want {
		t.Errorf("got %q, want %q", buf.String(), want)
	}
}

func TestRedactWriterUnchanged(t *testing.T) {
	var buf bytes.Buffer
	rw := NewRedactWriter(&buf, NewRedactor("geheim"))
	rw.Write([]byte("gewone regel\nzonder staart"))
	rw.Flush()
	if want := "gewone regel\nzonder staart"; buf.String() != want {
		t.Errorf("got %q, want %q", buf.String(), want)
	}
}

func TestRedactWriterPatterns(t *testing.T) {
	var buf bytes.Buffer
	rw := NewRedactWriter(&buf, NewRedactor())
	rw.Write([]byte("Authorization: Bearer xyz\npassword=abc123\n"))
	rw.Close()
	if strings.Contains(buf.String(), "xyz") || strings.Contains(buf.String(), "abc123") {
		t.Errorf("lek: %q", buf.String())
	}
}
