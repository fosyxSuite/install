package cli

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"fosyxinstaller/features/hosts"
)

func TestParseHostAddArgs(t *testing.T) {
	tok := []string{"pve1", "--address", "10.0.0.5", "--token-id", "root@pam!fosyx", "--token-secret-file", "t.txt"}
	tests := []struct {
		name string
		args []string
		want hostAddArgs
		bad  bool
	}{
		{"token", tok, hostAddArgs{Name: "pve1", Address: "10.0.0.5", Port: 8006, TokenID: "root@pam!fosyx", TokenSecretFile: "t.txt"}, false},
		{"vlag-volgorde vrij", []string{"--address=h", "--token-id=a@b!c", "--token-secret-file=-", "--port=8007", "p"},
			hostAddArgs{Name: "p", Address: "h", Port: 8007, TokenID: "a@b!c", TokenSecretFile: "-"}, false},
		{"ssh stdin", []string{"pve1", "--address", "h", "--ssh-key", "-"}, hostAddArgs{Name: "pve1", Address: "h", Port: 22, SSHKey: "-"}, false},
		{"zonder naam", tok[1:], hostAddArgs{}, true},
		{"zonder adres", []string{"pve1", "--ssh-key", "k"}, hostAddArgs{}, true},
		{"zonder auth", []string{"pve1", "--address", "h"}, hostAddArgs{}, true},
		{"beide auth", append(append([]string{}, tok...), "--ssh-key", "k"), hostAddArgs{}, true},
		{"token-id zonder geheim", []string{"pve1", "--address", "h", "--token-id", "a@b!c"}, hostAddArgs{}, true},
		{"geheim als vlag", []string{"pve1", "--address", "h", "--token-id", "a@b!c", "--token-secret", "xyz"}, hostAddArgs{}, true},
		{"slechte poort", append(append([]string{}, tok...), "--port", "0"), hostAddArgs{}, true},
		{"tweede positioneel", append(append([]string{}, tok...), "extra"), hostAddArgs{}, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseHostAddArgs(tc.args)
			if tc.bad {
				if !errors.Is(err, errHostUsage) || strings.Contains(err.Error(), "xyz") {
					t.Fatalf("verwacht errHostUsage, kreeg %v", err)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Errorf("got %+v, %v; want %+v", got, err, tc.want)
			}
		})
	}
}

func TestFormatHostList(t *testing.T) {
	msg := translations("nl")
	if got := formatHostList(nil, msg); got != "geen hosts\n" {
		t.Errorf("leeg: %q", got)
	}
	items := []hosts.Host{{Name: "pve1", Address: "10.0.0.5", AuthType: "token", Status: "onbekend", SecretName: "host-pve1-token"}}
	lines := strings.Split(strings.TrimSuffix(formatHostList(items, msg), "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("verwacht 2 regels: %q", lines)
	}
	if strings.Join(strings.Fields(lines[0]), " ") != "NAAM ADRES AUTHENTICATIE STATUS" ||
		strings.Join(strings.Fields(lines[1]), " ") != "pve1 10.0.0.5 token onbekend" {
		t.Errorf("tabel: %q", lines)
	}
	if strings.Contains(lines[1], "host-pve1-token") {
		t.Error("secret_name hoort niet in de tabel")
	}
}

func TestHostFailure(t *testing.T) {
	msg := translations("nl")
	tests := []struct {
		err  error
		want string
	}{
		{hosts.ErrHostLimit, "één host"},
		{hosts.ErrHostExists, `"pve1"`},
		{hosts.ErrHostNotFound, `"pve1"`},
		{fmt.Errorf("%w: adres is leeg", hosts.ErrInvalidHost), "adres is leeg"},
		{errors.New("schijf vol"), "schijf vol"},
	}
	for _, tc := range tests {
		got := hostFailure(tc.err, "pve1", msg)
		if !strings.Contains(got, tc.want) || strings.HasSuffix(got, "\n") {
			t.Errorf("%v -> %q, verwacht %q", tc.err, got, tc.want)
		}
	}
}

func TestHostCommandsAreRegistered(t *testing.T) {
	for _, name := range []string{"host add", "host list", "host remove"} {
		cmd, _, found := findCommand(commands(), strings.Fields(name))
		if !found || cmd.name != name {
			t.Errorf("commando %q ontbreekt", name)
		}
	}
}
