package cli

import "testing"

func TestResolveSSHPortAndHostkeyFingerprintWithoutKey(t *testing.T) {
	rf := parseReal(t, "--address", "127.0.0.1", "--port", "8443", "--ssh-port", "2222", "--hostkey-fingerprint", "SHA256:abc")
	ro, err := rf.resolve(envOf(nil), readOf(nil), "")
	if err != nil || ro.SSH == nil {
		t.Fatalf("ro=%+v err=%v", ro, err)
	}
	if ro.SSH.Addr != "127.0.0.1:2222" || ro.SSH.Fingerprint != "SHA256:abc" || len(ro.SSH.PrivateKeyPEM) != 0 {
		t.Fatalf("ssh=%+v", ro.SSH)
	}
}

func TestResolveSSHPortWithoutFingerprintIsReadableError(t *testing.T) {
	_, err := parseReal(t, "--address", "h", "--ssh-port", "2222").resolve(envOf(nil), readOf(nil), "")
	if err == nil || !contains(err.Error(), "FOSYX_SSH_FINGERPRINT") {
		t.Fatalf("err=%v", err)
	}
}

func TestResolveSSHFromEnvOnly(t *testing.T) {
	env := map[string]string{"FOSYX_SSH_PORT": "2200", "FOSYX_SSH_FINGERPRINT": "SHA256:e"}
	ro, err := parseReal(t, "--address", "h").resolve(envOf(env), readOf(nil), "")
	if err != nil || ro.SSH == nil || ro.SSH.Addr != "h:2200" {
		t.Fatalf("ro=%+v err=%v", ro, err)
	}
}

func TestCoreAPIBasePrecedence(t *testing.T) {
	cases := []struct {
		env  map[string]string
		want string
	}{
		{nil, ""},
		{map[string]string{"FOSYX_GITHUB_API": "http://old"}, "http://old"},
		{map[string]string{"FOSYX_GITHUB_API": "http://old", "FOSYX_CORE_API_BASE": "http://new"}, "http://new"},
	}
	for _, c := range cases {
		if got := coreAPIBase(envOf(c.env)); got != c.want {
			t.Errorf("coreAPIBase(%v)=%q, want %q", c.env, got, c.want)
		}
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
