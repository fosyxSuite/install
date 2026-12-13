package cli

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"fosyxinstaller/features/adapters"
)

// fakeAuth bootst Proxmox na en onthoudt de volgorde van de stappen.
type fakeAuth struct {
	calls     *[]string
	needTFA   []string // typen; leeg = geen tweede factor
	badLogin  bool
	deleteErr error
	tokenName string
}

func (f *fakeAuth) rec(s string) { *f.calls = append(*f.calls, s) }

func (f *fakeAuth) Login(_ context.Context, user, pw string) (adapters.PVESession, error) {
	f.rec("login")
	if f.badLogin {
		return adapters.PVESession{}, adapters.ErrLoginRejected
	}
	return adapters.PVESession{User: user, Ticket: "TICKETGEHEIM", NeedTFA: len(f.needTFA) > 0, TFATypes: f.needTFA}, nil
}

func (f *fakeAuth) AnswerTFA(_ context.Context, s adapters.PVESession, code string) (adapters.PVESession, error) {
	f.rec("tfa")
	if code != "123456" {
		return s, adapters.ErrTFACodeWrong
	}
	s.NeedTFA = false
	return s, nil
}

func (f *fakeAuth) CreateToken(_ context.Context, _ adapters.PVESession, name string) (string, error) {
	f.rec("create")
	f.tokenName = name
	return "TOKENGEHEIM", nil
}

func (f *fakeAuth) DeleteToken(_ context.Context, _ adapters.PVESession, name string) error {
	f.rec("delete")
	return f.deleteErr
}

func useFakeAuth(t *testing.T, f *fakeAuth) {
	t.Helper()
	old := wizardAuthConnect
	wizardAuthConnect = func(string, string) adapters.PVEAuth { return f }
	t.Cleanup(func() { wizardAuthConnect = old })
	t.Setenv(adapters.EnvToken, "")
}

func newFake() (*fakeAuth, *[]string) {
	calls := &[]string{}
	return &fakeAuth{calls: calls}, calls
}

func loginConn(t *testing.T, in string) (wizardConn, wizardIO, string, error) {
	t.Helper()
	var out strings.Builder
	w := wizardIO{in: newReader(in), out: testOutput(&out), temp: &wizardTemp{}}
	c, err := askWizardConnection(context.Background(), w)
	return c, w, out.String(), err
}

func TestLoginMakesTemporaryTokenWithRandomNameAndExplains(t *testing.T) {
	f, calls := newFake()
	useFakeAuth(t, f)
	stubConnect(t, &stubPM{nodes: []string{"pve1"}}, nil)
	c, w, out, err := loginConn(t, "pve.lan\n\n\nWACHTWOORD\n\n")
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^root@pam!fosyx-installer-[a-z0-9]{6}$`).MatchString(c.TokenID) || c.Secret != "TOKENGEHEIM" {
		t.Fatalf("token %q", c.TokenID)
	}
	if strings.Join(*calls, ",") != "login,create" || !w.temp.created {
		t.Fatalf("stappen %v", *calls)
	}
	for _, want := range []string{"root@pam", "tijdelijk", "verwijdert"} {
		if !strings.Contains(out, want) {
			t.Errorf("uitleg mist %q: %q", want, out)
		}
	}
	if strings.Contains(out, "WACHTWOORD") || strings.Contains(out, "TOKENGEHEIM") {
		t.Fatalf("lek: %q", out)
	}
}

func TestLoginAcceptsOtherUserAndRepeatsEmptyPassword(t *testing.T) {
	f, calls := newFake()
	useFakeAuth(t, f)
	stubConnect(t, &stubPM{nodes: []string{"pve1"}}, nil)
	c, _, out, err := loginConn(t, "pve.lan\n\nadmin@pve\n\nPW\n\n")
	if err != nil || !strings.HasPrefix(c.TokenID, "admin@pve!fosyx-installer-") || strings.Count(out, "wachtwoord") < 2 {
		t.Fatalf("%q %v %q", c.TokenID, err, out)
	}
	if len(*calls) != 2 {
		t.Fatalf("login mag pas na een wachtwoord: %v", *calls)
	}
}

func TestLoginTOTPRetriesThenContinues(t *testing.T) {
	f, calls := newFake()
	f.needTFA = []string{"recovery", "totp"}
	useFakeAuth(t, f)
	stubConnect(t, &stubPM{nodes: []string{"pve1"}}, nil)
	_, _, out, err := loginConn(t, "pve.lan\n\n\nPW\n000000\n123456\n\n")
	if err != nil || strings.Join(*calls, ",") != "login,tfa,tfa,create" {
		t.Fatalf("%v %v", *calls, err)
	}
	if !strings.Contains(out, "onjuist") || strings.Contains(out, "123456") || strings.Contains(out, "000000") {
		t.Fatalf("%q", out)
	}
}

func TestLoginTOTPWrongThreeTimesIsFatal(t *testing.T) {
	f, calls := newFake()
	f.needTFA = []string{"totp"}
	useFakeAuth(t, f)
	_, _, _, err := loginConn(t, "pve.lan\n\n\nPW\n1\n2\n3\n4\n")
	if err == nil || !isWizardFatal(err) || strings.Join(*calls, ",") != "login,tfa,tfa,tfa" {
		t.Fatalf("%v %v", err, *calls)
	}
}

func TestLoginOtherSecondFactorStopsWithManualTokenAdvice(t *testing.T) {
	for _, types := range [][]string{{"webauthn"}, {"recovery"}, {"yubico"}} {
		f, calls := newFake()
		f.needTFA = types
		useFakeAuth(t, f)
		_, _, _, err := loginConn(t, "pve.lan\n\n\nPW\n")
		if err == nil || !isWizardFatal(err) || !strings.Contains(err.Error(), "FOSYX_PVE_TOKEN") || !strings.Contains(err.Error(), "--token-id") {
			t.Fatalf("%v: %v", types, err)
		}
		if strings.Join(*calls, ",") != "login" {
			t.Fatalf("geen code vragen of token maken: %v", *calls)
		}
	}
}

func TestLoginWrongCredentialsIsFatalWithoutPassword(t *testing.T) {
	f, calls := newFake()
	f.badLogin = true
	useFakeAuth(t, f)
	_, _, out, err := loginConn(t, "pve.lan\n\n\nGEHEIMWW\n")
	want := "Inloggen bij Proxmox mislukt: gebruikersnaam of wachtwoord onjuist"
	if err == nil || err.Error() != want || strings.Contains(out, "GEHEIMWW") || strings.Join(*calls, ",") != "login" {
		t.Fatalf("%v %q", err, out)
	}
}

func TestTokenFromEnvSkipsLoginAndNeverTouchesTokens(t *testing.T) {
	f, calls := newFake()
	useFakeAuth(t, f)
	t.Setenv(adapters.EnvToken, "S3CR3T")
	stubConnect(t, &stubPM{nodes: []string{"pve1"}}, nil)
	_, w, out, err := loginConn(t, "pve.lan\n\n\n\n")
	if err != nil || len(*calls) != 0 || w.temp.created || strings.Contains(out, "Proxmox-gebruikersnaam") {
		t.Fatalf("%v %v %q", err, *calls, out)
	}
	releaseWizardToken(context.Background(), w)
	if len(*calls) != 0 {
		t.Fatal("verwijderde een token dat niet van ons is")
	}
}

func TestReleaseDeletesOnceAndWarnsWithIDWithoutSecret(t *testing.T) {
	f, calls := newFake()
	f.deleteErr = errors.New("status 500 TOKENGEHEIM")
	var out strings.Builder
	w := wizardIO{out: testOutput(&out), temp: &wizardTemp{auth: f, sess: adapters.PVESession{User: "root@pam"}, name: "fosyx-installer-abc123", created: true}}
	releaseWizardToken(context.Background(), w)
	releaseWizardToken(context.Background(), w)
	if strings.Join(*calls, ",") != "delete" {
		t.Fatalf("%v", *calls)
	}
	if !strings.Contains(out.String(), "root@pam!fosyx-installer-abc123") || strings.Contains(out.String(), "TOKENGEHEIM") {
		t.Fatalf("%q", out.String())
	}
}

func TestWizardWithoutTerminalMentionsTokenEnvAndAsksNothing(t *testing.T) {
	f, calls := newFake()
	useFakeAuth(t, f)
	wizardEnv(t, false)
	code, _, stderr := trustRun(strings.NewReader(""), "--adapter", "real", "wizard")
	if code != 2 || !strings.Contains(stderr, "FOSYX_PVE_TOKEN") || len(*calls) != 0 {
		t.Fatalf("code %d %q %v", code, stderr, *calls)
	}
}

func TestRealWizardLoginEndToEndOrderAndNoSecretAnywhere(t *testing.T) {
	wizardEnv(t, true)
	f, calls := newFake()
	useFakeAuth(t, f)
	stubConnect(t, &stubPM{
		nodes:    []string{"pve1"},
		storages: []adapters.Storage{{Name: "local-lvm", Content: []string{"rootdir"}}},
		bridges:  []adapters.Bridge{{Name: "vmbr0"}},
	}, nil)
	save := filepath.Join(t.TempDir(), "opgeslagen.json")
	in := "pve.lan\n\n\nWACHTWOORD\n\n\n\n\n\n\n\n\n" + save + "\nnee\n"
	code, stdout, stderr := trustRun(strings.NewReader(in), "--adapter", "real", "wizard")
	all := stdout + stderr
	for _, secret := range []string{"WACHTWOORD", "TOKENGEHEIM", "TICKETGEHEIM"} {
		if strings.Contains(all, secret) {
			t.Fatalf("%s lekt (code %d): %q", secret, code, all)
		}
	}
	if strings.Join(*calls, ",") != "login,create,delete" {
		t.Fatalf("volgorde %v (code %d, %q)", *calls, code, all)
	}
	saved, err := os.ReadFile(save)
	if err == nil && (strings.Contains(string(saved), "fosyx-installer-") || strings.Contains(string(saved), "TOKENGEHEIM")) {
		t.Fatalf("token in configuratiebestand: %s", saved)
	}
}
