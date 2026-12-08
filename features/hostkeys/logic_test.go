package hostkeys

import (
	"errors"
	"testing"
)

func TestNormalizeFingerprint(t *testing.T) {
	for _, tc := range []struct {
		in, want string
		bad      bool
	}{
		{in: "SHA256:AbC", want: "SHA256:AbC"},
		{in: "  sha256:AbC=  ", want: "SHA256:AbC"},
		{in: "SHA256:juist", want: "SHA256:juist"},
		{in: "", bad: true},
		{in: "SHA256:", bad: true},
		{in: "MD5:aa:bb", bad: true},
		{in: "abc", bad: true},
		{in: "SHA256:a b", bad: true},
	} {
		got, err := NormalizeFingerprint(tc.in)
		if tc.bad {
			if !errors.Is(err, ErrBadFingerprint) {
				t.Errorf("%q: fout = %v", tc.in, err)
			}
			continue
		}
		if err != nil || got != tc.want {
			t.Errorf("%q = %q, %v; wil %q", tc.in, got, err, tc.want)
		}
	}
}

func TestDecide(t *testing.T) {
	for _, tc := range []struct {
		stored    string
		hasStored bool
		shown     string
		want      Decision
	}{
		{"", false, "SHA256:a", DecisionAsk},
		{"SHA256:a", true, "SHA256:a", DecisionKnown},
		{"SHA256:a", true, "SHA256:b", DecisionChanged},
		{"SHA256:x", false, "SHA256:a", DecisionAsk},
	} {
		if got := Decide(tc.stored, tc.hasStored, tc.shown); got != tc.want {
			t.Errorf("Decide(%q,%v,%q) = %s, wil %s", tc.stored, tc.hasStored, tc.shown, got, tc.want)
		}
	}
}

func TestParseAnswer(t *testing.T) {
	for in, want := range map[string]bool{
		"ja": true, "JA\n": true, " j ": true, "y": true, "Yes": true,
		"": false, "nee": false, "n": false, "no": false, "jaa": false,
	} {
		if got := ParseAnswer(in); got != want {
			t.Errorf("ParseAnswer(%q) = %v, wil %v", in, got, want)
		}
	}
}
