package adapters

import "context"

// ChangedFingerprint is de andere hostsleutel die het scenario 'sleutel-gewijzigd' toont.
const ChangedFingerprint = "SHA256:GEWIJZIGDGEWIJZIGDGEWIJZIGDGEWIJZIGDGEWIJ00"

// keyedSSH is een nep-SSH die sc.HostKey toont in plaats van FakeFingerprint.
type keyedSSH struct {
	*FakeSSH
	key string
}

// NewSSH bouwt alleen de SSH-adapter: nep (volgt sc, met sc.HostKey als die gezet is)
// of echt. Het maakt geen netwerkverbinding.
func NewSSH(kind string, sc Scenario) SSHClient {
	if kind != AdapterFake {
		return NewRealSSH()
	}
	fake := NewFakeSSH(sc)
	if sc.HostKey == "" {
		return fake
	}
	return &keyedSSH{FakeSSH: fake, key: sc.HostKey}
}

func (s *keyedSSH) HostKeyFingerprint(ctx context.Context, addr string) (string, error) {
	if _, err := s.FakeSSH.HostKeyFingerprint(ctx, addr); err != nil {
		return "", err
	}
	return s.key, nil
}

func (s *keyedSSH) Connect(ctx context.Context, t SSHTarget) error {
	fp := ""
	if t.Fingerprint == s.key {
		fp = FakeFingerprint
	}
	t.Fingerprint = fp
	return s.FakeSSH.Connect(ctx, t)
}
