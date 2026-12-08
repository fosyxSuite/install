package hosts

import (
	"errors"
	"strings"
	"testing"
)

func validInput() AddInput {
	return AddInput{Name: "pve1", Address: "10.0.0.5", Port: 8006, AuthType: AuthToken, TokenID: "root@pam!fosyx", Secret: []byte("geheim")}
}

func TestValidateHost(t *testing.T) {
	tests := []struct {
		name   string
		change func(*AddInput)
		bad    bool
	}{
		{"geldig token", func(*AddInput) {}, false},
		{"geldig ssh zonder token-id", func(in *AddInput) { in.AuthType = AuthSSH; in.TokenID = ""; in.Port = 22 }, false},
		{"lege naam", func(in *AddInput) { in.Name = "" }, true},
		{"naam met spatie", func(in *AddInput) { in.Name = "pve 1" }, true},
		{"leeg adres", func(in *AddInput) { in.Address = "" }, true},
		{"adres met spatie", func(in *AddInput) { in.Address = "10.0.0.5 x" }, true},
		{"poort nul", func(in *AddInput) { in.Port = 0 }, true},
		{"poort te hoog", func(in *AddInput) { in.Port = 70000 }, true},
		{"onbekend type", func(in *AddInput) { in.AuthType = "wachtwoord" }, true},
		{"token zonder id", func(in *AddInput) { in.TokenID = "" }, true},
		{"leeg geheim", func(in *AddInput) { in.Secret = nil }, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			in := validInput()
			tc.change(&in)
			err := ValidateHost(in)
			if tc.bad != (err != nil) {
				t.Fatalf("fout = %v", err)
			}
			if err != nil && (!errors.Is(err, ErrInvalidHost) || strings.Contains(err.Error(), "geheim")) {
				t.Errorf("verkeerde fout: %v", err)
			}
		})
	}
}

func TestSecretName(t *testing.T) {
	if SecretName("pve1", AuthToken) != "host-pve1-token" || SecretName("pve1", AuthSSH) != "host-pve1-ssh" {
		t.Error("verkeerde geheimnaam")
	}
}
