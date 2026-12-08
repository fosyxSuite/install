package cli

import "testing"

func TestParseTrustArgs(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want trustArgs
		bad  bool
	}{
		{args: []string{"pve1"}, want: trustArgs{Name: "pve1"}},
		{args: []string{"pve1", "--address", "10.0.0.5"}, want: trustArgs{Name: "pve1", Address: "10.0.0.5"}},
		{args: []string{"--hostkey-fingerprint", "SHA256:x", "pve1"}, want: trustArgs{Name: "pve1", Fingerprint: "SHA256:x"}},
		{args: []string{"pve1", "--address=h", "--hostkey-fingerprint=SHA256:y"}, want: trustArgs{Name: "pve1", Address: "h", Fingerprint: "SHA256:y"}},
		{args: nil, bad: true},
		{args: []string{"--address", "h"}, bad: true},
		{args: []string{"a", "b"}, bad: true},
		{args: []string{"pve1", "--address"}, bad: true},
		{args: []string{"pve1", "--address", ""}, bad: true},
		{args: []string{"pve1", "--onbekend", "x"}, bad: true},
	} {
		got, err := parseTrustArgs(tc.args)
		if tc.bad {
			if err == nil {
				t.Errorf("%v: fout verwacht", tc.args)
			}
			continue
		}
		if err != nil || got != tc.want {
			t.Errorf("%v = %+v, %v; wil %+v", tc.args, got, err, tc.want)
		}
	}
}
