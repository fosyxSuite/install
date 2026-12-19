package cli

import "testing"

var okProbe = LocalProbe{HasPveversion: true, HasEtcPve: true, HasPvesh: true, UID: 0}

func TestIsProxmoxShellNeedsAllThree(t *testing.T) {
	cases := []struct {
		p    LocalProbe
		want bool
	}{
		{okProbe, true},
		{LocalProbe{HasEtcPve: true, HasPvesh: true}, false},
		{LocalProbe{HasPveversion: true, HasPvesh: true}, false},
		{LocalProbe{HasPveversion: true, HasEtcPve: true}, false},
	}
	for _, c := range cases {
		if got := IsProxmoxShell(c.p); got != c.want {
			t.Errorf("%+v: %v", c.p, got)
		}
	}
}

func TestCheckLocalRoot(t *testing.T) {
	if CheckLocalRoot(okProbe) != "" {
		t.Error("root moet slagen")
	}
	p := okProbe
	p.UID = 1000
	if CheckLocalRoot(p) != "start als root: sudo ./fosyx-installer" {
		t.Error("verkeerde melding")
	}
}

func TestLocalConfirmationAnswerParsing(t *testing.T) {
	cases := []struct {
		in      string
		yes, ok bool
	}{
		{"yes", true, true}, {" YES\n", true, true}, {"y", true, true},
		{"no", false, true}, {"N", false, true},
		{"", false, false}, {"misschien", false, false},
	}
	for _, c := range cases {
		y, o := ParseYesNo(c.in)
		if y != c.yes || o != c.ok {
			t.Errorf("%q: %v %v", c.in, y, o)
		}
	}
}

func TestDetectPVEPort(t *testing.T) {
	ss := `LISTEN 0 4096 *:8007 *:* users:(("pveproxy",pid=1,fd=6))
LISTEN 0 128 0.0.0.0:22 0.0.0.0:* users:(("sshd",pid=2,fd=3))`
	cases := []struct {
		name, listen, conf string
		want               int
	}{
		{"luisterend wint", ss, "LISTEN_PORT=9000", 8007},
		{"config", "", "LISTEN_PORT=9000\n", 9000},
		{"standaard", "", "", 8006},
		{"ongeldig", "", "LISTEN_PORT=abc", 8006},
		{"sshd telt niet", "LISTEN 0 128 0.0.0.0:22 0.0.0.0:* users:((\"sshd\"))", "", 8006},
	}
	for _, c := range cases {
		if got := DetectPVEPort(c.listen, c.conf); got != c.want {
			t.Errorf("%s: %d", c.name, got)
		}
	}
}

func TestDecideLocalStart(t *testing.T) {
	ss := `LISTEN 0 4096 *:8007 *:* users:(("pveproxy",pid=1,fd=6))`
	if d := DecideLocalStart(LocalProbe{}, "yes", "", ""); d.Action != "none" {
		t.Errorf("geen proxmox: %+v", d)
	}
	p := okProbe
	p.UID = 1000
	if d := DecideLocalStart(p, "yes", "", ""); d.Action != "stop" || d.ExitCode != 1 || d.Message != LocalNotRootMessage {
		t.Errorf("geen root: %+v", d)
	}
	if d := DecideLocalStart(okProbe, "no", "", ""); d.Action != "stop" || d.ExitCode != 0 || d.Changed {
		t.Errorf("no: %+v", d)
	}
	if d := DecideLocalStart(okProbe, "?", "", ""); d.ExitCode != 2 {
		t.Errorf("onbekend: %+v", d)
	}
	d := DecideLocalStart(okProbe, "yes", ss, "")
	if d.Action != "install" || d.Server != "localhost" || d.Port != 8007 {
		t.Errorf("yes: %+v", d)
	}
	if DecideLocalStart(okProbe, "yes", "", "").Port != 8006 {
		t.Error("standaardpoort")
	}
}

func TestLocalConfirmPromptIsExact(t *testing.T) {
	if LocalConfirmPrompt != "FosyxCore wordt op deze machine geïnstalleerd. Akkoord? (yes/no)" {
		t.Error("vraag wijkt af")
	}
}
