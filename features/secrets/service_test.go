package secrets

import (
	"bytes"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestServiceEncryptsWithFreshNonce(t *testing.T) {
	t.Setenv("APP_MASTER_KEY", strings.Repeat("12", masterKeySize))
	service := startService(t)
	plaintext := []byte("geheim")

	first := encryptSecret(t, service, plaintext)
	second := encryptSecret(t, service, plaintext)
	if bytes.Equal(first, second) {
		t.Fatal("twee versleutelingen van dezelfde waarde moeten verschillen")
	}
	for _, ciphertext := range [][]byte{first, second} {
		if bytes.Contains(ciphertext, plaintext) {
			t.Fatal("de versleutelde uitvoer bevat klaartekst")
		}
		got, err := service.Decrypt(ciphertext)
		if err != nil || !bytes.Equal(got, plaintext) {
			t.Fatal("ontsleuteling gaf de oorspronkelijke waarde niet terug")
		}
	}
}

func TestServiceRejectsUnauthenticatedData(t *testing.T) {
	key := strings.Repeat("12", masterKeySize)
	otherKey := strings.Repeat("34", masterKeySize)
	t.Setenv("APP_MASTER_KEY", key)
	service := startService(t)
	ciphertext := encryptSecret(t, service, []byte("geheim"))

	t.Setenv("APP_MASTER_KEY", otherKey)
	otherService := startService(t)

	changedNonce := bytes.Clone(ciphertext)
	changedNonce[0] ^= 1
	changedTag := bytes.Clone(ciphertext)
	changedTag[len(changedTag)-1] ^= 1

	tests := []struct {
		name       string
		service    *Service
		ciphertext []byte
	}{
		{name: "andere sleutel", service: otherService, ciphertext: ciphertext},
		{name: "gewijzigde nonce", service: service, ciphertext: changedNonce},
		{name: "gewijzigde tag", service: service, ciphertext: changedTag},
		{name: "afgekapt", service: service, ciphertext: ciphertext[:1]},
		{name: "leeg", service: service},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.service.Decrypt(tt.ciphertext)
			if err == nil || got != nil {
				t.Fatal("een ongeldig bericht moet een fout zonder klaartekst opleveren")
			}
			message := err.Error()
			if strings.Contains(message, "geheim") && message != errDecrypt.Error() {
				t.Fatal("de fout moet de vaste ontsleutelmelding gebruiken")
			}
			if strings.Contains(message, key) || strings.Contains(message, otherKey) || message != errDecrypt.Error() {
				t.Fatal("de fout moet uitsluitend de vaste ontsleutelmelding bevatten")
			}
		})
	}
}

func TestServiceCreatesAndReusesMasterKeyFile(t *testing.T) {
	unsetMasterKey(t)
	dir := filepath.Join(t.TempDir(), "data")
	t.Setenv("DATA_DIR", dir)
	first := startService(t)

	path := filepath.Join(dir, "master.key")
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal("de eerste start heeft geen sleutelbestand gemaakt")
	}
	if !info.Mode().IsRegular() || info.Size() != masterKeySize {
		t.Fatal("verwacht een regulier sleutelbestand met precies 32 bytes")
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("modus sleutelbestand = %04o, verwacht 0600", info.Mode().Perm())
	}

	plaintext := []byte("geheim")
	ciphertext := encryptSecret(t, first, plaintext)
	second := startService(t)
	got, err := second.Decrypt(ciphertext)
	if err != nil || !bytes.Equal(got, plaintext) {
		t.Fatal("de tweede start heeft de bestaande sleutel niet hergebruikt")
	}
}

func TestServicePrefersExplicitMasterKey(t *testing.T) {
	for _, tt := range []struct {
		name  string
		value string
		valid bool
	}{
		{name: "geldige sleutel", value: strings.Repeat("12", masterKeySize), valid: true},
		{name: "ongeldige lengte", value: hex.EncodeToString([]byte("gevoelig-kort"))},
		{name: "aanwezig maar leeg"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("DATA_DIR", dir)
			t.Setenv("APP_MASTER_KEY", tt.value)

			service, err := NewService()
			if tt.valid {
				if err != nil || service == nil {
					t.Fatal("service moet de omgevingssleutel accepteren")
				}
			} else if service != nil || err == nil || err.Error() != errInvalidMasterKey.Error() {
				t.Fatal("verwacht de vaste APP_MASTER_KEY-melding met de vereiste lengte")
			}
			if _, err := os.Lstat(filepath.Join(dir, "master.key")); !os.IsNotExist(err) {
				t.Fatal("bij een aanwezige APP_MASTER_KEY mag geen sleutelbestand ontstaan")
			}
		})
	}
}

func TestServicePreservesInvalidMasterKeyFile(t *testing.T) {
	unsetMasterKey(t)
	dir := t.TempDir()
	t.Setenv("DATA_DIR", dir)
	path := filepath.Join(dir, "master.key")
	original := []byte("gevoelige-onvolledige-sleutel")
	if err := os.WriteFile(path, original, 0o600); err != nil {
		t.Fatal("kon de sleutelbestandfixture niet schrijven")
	}

	if service, err := NewService(); service != nil || err == nil || err.Error() != errReadKeyFile.Error() {
		t.Fatal("verwacht de vaste foutmelding voor een onbruikbaar sleutelbestand")
	}
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, original) {
		t.Fatal("een onbruikbaar sleutelbestand moet behouden blijven")
	}
}

func startService(t *testing.T) *Service {
	t.Helper()
	service, err := NewService()
	if err != nil || service == nil {
		t.Fatal("kon de geheimenservice niet starten")
	}
	return service
}

func encryptSecret(t *testing.T, service *Service, plaintext []byte) []byte {
	t.Helper()
	ciphertext, err := service.Encrypt(plaintext)
	if err != nil || len(ciphertext) == 0 {
		t.Fatal("versleuteling leverde geen bericht op")
	}
	return ciphertext
}

func unsetMasterKey(t *testing.T) {
	t.Helper()
	t.Setenv("APP_MASTER_KEY", "")
	if err := os.Unsetenv("APP_MASTER_KEY"); err != nil {
		t.Fatal("kon APP_MASTER_KEY niet verwijderen voor de test")
	}
}
