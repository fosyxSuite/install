package cli

import "testing"

func TestParseSSHTarget(t *testing.T) {
	tests := []struct {
		in, user, addr string
		ok             bool
	}{
		{"root@192.0.2.10", "root", "192.0.2.10", true},
		{"admin@host.example:2222", "admin", "host.example:2222", true},
		{"192.0.2.10", "root", "192.0.2.10", true},
		{"@192.0.2.10", "", "", false},
		{"root@", "", "", false},
		{"", "", "", false},
		{"ro ot@h", "", "", false},
	}
	for _, tt := range tests {
		u, a, err := parseSSHTarget(tt.in)
		if (err == nil) != tt.ok || u != tt.user || a != tt.addr {
			t.Errorf("%q: got %q %q %v", tt.in, u, a, err)
		}
	}
}
