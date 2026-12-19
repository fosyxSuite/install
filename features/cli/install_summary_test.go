package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func noteWithIP(ip string, err error) *adminPasswordNote {
	return &adminPasswordNote{CoreIPv4: func(context.Context) (string, error) { return ip, err }}
}

func TestSummaryURLOnlyIPv4(t *testing.T) {
	cases := []struct {
		in, want string
		ok       bool
	}{
		{"10.0.0.5", "https://10.0.0.5/", true},
		{"fe80::1", "", false},
		{"core.example.com", "", false},
		{"10.0.0.5/24", "", false},
		{"", "", false},
	}
	for _, c := range cases {
		got, ok := summaryURL(c.in)
		if got != c.want || ok != c.ok {
			t.Errorf("summaryURL(%q) = %q,%v", c.in, got, ok)
		}
	}
}

func TestSummaryHasFiveStepsInBothLanguages(t *testing.T) {
	for _, en := range []bool{false, true} {
		if n := len(summaryNextSteps(en)); n != 5 {
			t.Fatalf("english=%v: %d stappen", en, n)
		}
	}
}

func TestFormatSummaryOrder(t *testing.T) {
	s := installSummary{URL: "https://10.0.0.5/", NextSteps: summaryNextSteps(false)}
	text := formatSummary(s, false)
	order := []string{"URL: https://10.0.0.5/", "gebruiker: admin, wachtwoord: admin",
		"wijzig dit wachtwoord bij de eerste login", "1. ", "2. ", "3. ", "4. ", "5. "}
	pos := -1
	for _, part := range order {
		i := strings.Index(text, part)
		if i <= pos {
			t.Fatalf("%q staat niet op volgorde in:\n%s", part, text)
		}
		pos = i
	}
	if strings.Contains(text, "6. ") || !strings.Contains(text, "PostgreSQL") || !strings.Contains(text, "Ceph") {
		t.Fatalf("stappen kloppen niet:\n%s", text)
	}
}

func TestFinishInstallJSONAddsFieldsOnSuccess(t *testing.T) {
	var out bytes.Buffer
	code := finishInstallJSON(exitOK, []byte(`{"status":"ok"}`+"\n"), &out, noteWithIP("10.0.0.5", nil), false)
	if code != exitOK {
		t.Fatalf("code %d", code)
	}
	var doc map[string]any
	if err := json.Unmarshal(out.Bytes(), &doc); err != nil {
		t.Fatalf("geen één JSON-document: %v\n%s", err, out.String())
	}
	steps, _ := doc["next_steps"].([]any)
	if doc["url"] != "https://10.0.0.5/" || doc["admin_user"] != "admin" || doc["must_change_password"] != true || len(steps) != 5 || doc["status"] != "ok" {
		t.Fatalf("velden kloppen niet: %v", doc)
	}
	if bytes.Count(out.Bytes(), []byte("\n")) != 1 {
		t.Fatalf("meer dan één regel: %q", out.String())
	}
}

func TestFinishInstallJSONNoSummaryOnFailureOrNoIPv4(t *testing.T) {
	raw := []byte(`{"status":"failed"}` + "\n")
	for name, c := range map[string]struct {
		code int
		note *adminPasswordNote
	}{
		"failure": {exitFailure, noteWithIP("10.0.0.5", nil)},
		"ipv6":    {exitOK, noteWithIP("fe80::1", nil)},
		"error":   {exitOK, noteWithIP("", errors.New("x"))},
		"nonote":  {exitOK, nil},
	} {
		var out bytes.Buffer
		if got := finishInstallJSON(c.code, raw, &out, c.note, false); got != c.code {
			t.Errorf("%s: code %d", name, got)
		}
		if out.String() != string(raw) {
			t.Errorf("%s: uitvoer gewijzigd: %s", name, out.String())
		}
	}
}
