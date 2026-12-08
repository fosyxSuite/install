package state

import (
	"strings"
	"testing"
)

func TestRedactLogMessage(t *testing.T) {
	pem := "-----BEGIN OPENSSH PRIVATE KEY-----\nabc123\n-----END OPENSSH PRIVATE KEY-----"
	tests := []struct {
		name    string
		msg     string
		secrets []string
		gone    string
	}{
		{"token-patroon", "API weigerde token=abc123XYZ voor host", nil, "abc123XYZ"},
		{"wachtwoord-patroon", "login mislukt password=Geheim!1", nil, "Geheim!1"},
		{"bekend geheim", "verbinding met s3cr3t-waarde mislukt", []string{"s3cr3t-waarde"}, "s3cr3t-waarde"},
		{"bearer", "Authorization: Bearer eyJhbGciOi", nil, "eyJhbGciOi"},
		{"privesleutel", "fout: " + pem, nil, "abc123"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := RedactLogMessage(tt.msg, tt.secrets)
			if strings.Contains(got, tt.gone) {
				t.Fatalf("geheim lekt: %q", got)
			}
			if !strings.Contains(got, "***") {
				t.Fatalf("geen masker in %q", got)
			}
		})
	}
}

func TestRedactLogMessageKeepsPlainText(t *testing.T) {
	if got := RedactLogMessage("start", []string{"x-geheim"}); got != "start" {
		t.Fatalf("got %q", got)
	}
}
