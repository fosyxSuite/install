package cli

import (
	"context"
	"crypto/rand"
	"errors"
	"io"
	"os"
	"os/signal"

	"fosyxinstaller/features/adapters"
)

const (
	wizardDefaultUser   = "root@pam"
	wizardMaxTries      = 3
	wizardNeedTokenHint = " Zet FOSYX_PVE_TOKEN (het API-geheim) en geef --token-id op, of voer de wizard uit in een terminal."
	wizardLoginIntro    = "Geen FOSYX_PVE_TOKEN gevonden. Log in met een Proxmox-account: de wizard maakt daarmee tijdelijk een API-token aan en verwijdert dat na de installatie. Het wachtwoord wordt niet bewaard."
)

// wizardAuthConnect maakt de login-client; vervangbaar in tests.
var wizardAuthConnect = func(address, certFP string) adapters.PVEAuth {
	return adapters.NewRealPVEAuth(address, certFP)
}

// wizardTemp is het zelf gemaakte token. Het geheim wordt NIET bewaard (alleen in wizardConn.Secret).
type wizardTemp struct {
	auth    adapters.PVEAuth
	sess    adapters.PVESession
	name    string
	created bool
}

// ID is het token-id, bv. root@pam!fosyx-installer-abc123.
func (t *wizardTemp) ID() string { return adapters.TokenIDFor(t.sess.User, t.name) }

// wizardFatalError is een fout waarna opnieuw proberen geen zin heeft (verkeerd wachtwoord, niet-ondersteunde
// tweede factor, te veel foute codes): de wizard stopt met exitcode 1 en de tekst van de fout.
type wizardFatalError struct{ msg string }

func (e wizardFatalError) Error() string { return e.msg }

// wizardAuthenticate zet conn.TokenID en conn.Secret. Is os.Getenv(adapters.EnvToken) gevuld: vraag
// "API-token-id" [root@pam!fosyx] en gebruik de omgeving als geheim (gaat voor; geen login, geen token maken of
// verwijderen). Anders askWizardLogin. Voeg het geheim toe aan w.out.redact (indien niet nil).
func wizardAuthenticate(ctx context.Context, w wizardIO, conn *wizardConn) error {
	secret := os.Getenv(adapters.EnvToken)
	if secret == "" {
		return askWizardLogin(ctx, w, conn)
	}
	id, err := askWizardText(w, "API-token-id", wizardDefaultTokenID)
	if err != nil {
		return err
	}
	conn.TokenID, conn.Secret = id, secret
	if w.out.redact != nil {
		w.out.redact.Add(secret)
	}
	return nil
}

// askWizardLogin: toon wizardLoginIntro; vraag met askWizardText "Proxmox-gebruikersnaam" [root@pam]; vraag
// het wachtwoord met readWizardSecret (geen echo; leeg = melding en opnieuw, max. 3 keer, dan wizardFatalError).
// Voeg het wachtwoord meteen toe aan w.out.redact. Heeft w.temp al een token (eerdere poging): eerst
// releaseWizardToken. Maak auth = wizardAuthConnect(joinAddress(conn.Address, conn.Port), conn.CertFP) en roep
// wizardLogin aan. Bij een certificaatfout (isWizardCertErr) en lege conn.CertFP: vraag de SHA-256-vingerafdruk
// (leeg = overslaan, dan de fout teruggeven), zet conn.CertFP en probeer opnieuw. Maak dan de naam met
// adapters.NewTokenName(crypto/rand.Reader), roep auth.CreateToken aan, zet w.temp (created=true) en
// conn.TokenID = temp.ID(), conn.Secret = het geheim, en voeg geheim en ticket toe aan w.out.redact.
// ErrLoginRejected -> wizardFatalError met de tekst van de fout (exact "Inloggen bij Proxmox mislukt:
// gebruikersnaam of wachtwoord onjuist"). Andere fouten (onbereikbaar) ongewijzigd teruggeven: de aanroeper
// toont wizardConnMessage en vraagt opnieuw om adres. Wachtwoord, code, ticket en geheim komen nooit in een
// melding. Splits zo nodig in kleine helpers.
func askWizardLogin(ctx context.Context, w wizardIO, conn *wizardConn) error {
	if err := wizardPrompt(w, wizardLoginIntro+"\n"); err != nil {
		return err
	}
	user, err := askWizardText(w, "Proxmox-gebruikersnaam", wizardDefaultUser)
	if err != nil {
		return err
	}
	password, err := askWizardPassword(w)
	if err != nil {
		return err
	}
	if w.temp != nil && w.temp.created {
		releaseWizardToken(ctx, w)
	}
	auth := wizardAuthConnect(joinAddress(conn.Address, conn.Port), conn.CertFP)
	sess, err := wizardLogin(ctx, w, auth, user, password)
	if err != nil && isWizardCertErr(err) && conn.CertFP == "" && !isWizardFatal(err) {
		fp, ferr := askWizardText(w, "SHA-256-vingerafdruk van het certificaat (leeg = overslaan)", "")
		if ferr != nil {
			return ferr
		}
		if fp == "" {
			return err
		}
		conn.CertFP = fp
		auth = wizardAuthConnect(joinAddress(conn.Address, conn.Port), conn.CertFP)
		sess, err = wizardLogin(ctx, w, auth, user, password)
	}
	if errors.Is(err, adapters.ErrLoginRejected) {
		return wizardFatalError{adapters.ErrLoginRejected.Error()}
	}
	if err != nil {
		return err
	}
	addRedact(w, sess.Ticket, sess.CSRF)
	name, err := adapters.NewTokenName(rand.Reader)
	if err != nil {
		return err
	}
	secret, err := auth.CreateToken(ctx, sess, name)
	if err != nil {
		return err
	}
	addRedact(w, secret)
	temp := w.temp
	if temp == nil {
		temp = &wizardTemp{}
	}
	*temp = wizardTemp{auth: auth, sess: sess, name: name, created: true}
	conn.TokenID, conn.Secret = temp.ID(), secret
	return nil
}

// wizardLogin doet de login met user/password en de tweede factor. Roep auth.Login aan. Is s.NeedTFA: bevat
// s.TFATypes geen "totp" (adapters.TFASupported), geef dan wizardFatalError{adapters.ErrTFAUnsupported.Error()}.
// Vraag anders "Code van je authenticator-app (6 cijfers)" met readWizardSecret (geen echo) en roep
// auth.AnswerTFA aan. Bij adapters.ErrTFACodeWrong: melding "De code is onjuist." en opnieuw vragen; na de 3e foute
// code wizardFatalError ("tweede factor mislukt na 3 pogingen"). Voeg elke code toe aan w.out.redact. Geef de
// echte sessie (NeedTFA=false) terug.
func wizardLogin(ctx context.Context, w wizardIO, auth adapters.PVEAuth, user, password string) (adapters.PVESession, error) {
	s, err := auth.Login(ctx, user, password)
	if err != nil || !s.NeedTFA {
		return s, err
	}
	addRedact(w, s.Ticket)
	if !adapters.TFASupported(s.TFATypes) {
		return adapters.PVESession{}, wizardFatalError{adapters.ErrTFAUnsupported.Error()}
	}
	for try := 1; try <= wizardMaxTries; try++ {
		if err := wizardPrompt(w, "Code van je authenticator-app (6 cijfers): "); err != nil {
			return adapters.PVESession{}, err
		}
		code, err := readWizardSecret(w)
		if err != nil {
			return adapters.PVESession{}, err
		}
		_ = wizardPrompt(w, "\n")
		addRedact(w, code)
		real, err := auth.AnswerTFA(ctx, s, code)
		if err == nil {
			return real, nil
		}
		if !errors.Is(err, adapters.ErrTFACodeWrong) {
			return adapters.PVESession{}, err
		}
		if try < wizardMaxTries {
			if err := wizardPrompt(w, "De code is onjuist.\n"); err != nil {
				return adapters.PVESession{}, err
			}
		}
	}
	return adapters.PVESession{}, wizardFatalError{"tweede factor mislukt na 3 pogingen"}
}

// releaseWizardToken verwijdert het zelf gemaakte token met temp.auth.DeleteToken (naam, niet het geheim).
// Doe niets als w.temp nil is of niet created. Lukt het niet: toon via w.out.text de waarschuwing
// "Waarschuwing: het tijdelijke token <ID> kon niet worden verwijderd. Verwijder het zelf in Proxmox
// (Datacenter > Permissions > API Tokens)." zonder geheim en zonder de ruwe fout (alleen via
// w.out.redact.Redact als je die toevoegt). Zet created=false. Mag meermalen worden aangeroepen (tweede keer niets).
func releaseWizardToken(ctx context.Context, w wizardIO) {
	t := w.temp
	if t == nil || !t.created {
		return
	}
	t.created = false
	if err := t.auth.DeleteToken(ctx, t.sess, t.name); err != nil {
		w.out.text("Waarschuwing: het tijdelijke token " + t.ID() + " kon niet worden verwijderd. Verwijder het zelf in Proxmox " +
			"(Datacenter > Permissions > API Tokens).\n")
	}
}

// guardWizardInterrupt vangt Ctrl+C (os/signal, os.Interrupt en SIGTERM): roep dan releaseWizardToken aan
// en stop het proces met os.Exit(130). Geeft een stopfunctie terug (signal.Stop en goroutine laten eindigen)
// die de runWizard met defer aanroept. Is w.temp nil, geef dan een lege functie.
func guardWizardInterrupt(w wizardIO) func() {
	if w.temp == nil {
		return func() {}
	}
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, os.Interrupt)
	done := make(chan struct{})
	go interruptWatcher(ch, done, w)
	return func() { signal.Stop(ch); close(done) }
}

// interruptWatcher wacht op ch of done. Bij een signaal: releaseWizardToken(context.Background(), w) en os.Exit(130).
func interruptWatcher(ch <-chan os.Signal, done <-chan struct{}, w wizardIO) {
	select {
	case <-ch:
		releaseWizardToken(context.Background(), w)
		os.Exit(130)
	case <-done:
	}
}

// isWizardFatal is waar voor een wizardFatalError of io.EOF: opnieuw vragen heeft dan geen zin.
func isWizardFatal(err error) bool {
	var f wizardFatalError
	return errors.As(err, &f) || errors.Is(err, io.EOF)
}

// askWizardPassword vraagt het wachtwoord zonder echo; leeg = opnieuw (max. 3 keer).
func askWizardPassword(w wizardIO) (string, error) {
	for try := 1; try <= wizardMaxTries; try++ {
		if err := wizardPrompt(w, "Wachtwoord (wordt niet getoond): "); err != nil {
			return "", err
		}
		pw, err := readWizardSecret(w)
		if err != nil {
			return "", err
		}
		_ = wizardPrompt(w, "\n")
		if pw != "" {
			addRedact(w, pw)
			return pw, nil
		}
		if err := wizardPrompt(w, "Het wachtwoord mag niet leeg zijn.\n"); err != nil {
			return "", err
		}
	}
	return "", wizardFatalError{"geen wachtwoord ingevuld"}
}

// addRedact voegt geheimen toe aan de redactor van de uitvoer.
func addRedact(w wizardIO, secrets ...string) {
	if w.out.redact == nil {
		return
	}
	for _, s := range secrets {
		if s != "" {
			w.out.redact.Add(s)
		}
	}
}
