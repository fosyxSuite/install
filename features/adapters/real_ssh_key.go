package adapters

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
)

// ephemeralKeyPEM maakt een tijdelijke ed25519-sleutel (PKCS#8 PEM) alleen in het geheugen.
// Hij wordt gebruikt als er geen SSH-sleutel is opgegeven; de server blijft gepind op de vingerafdruk.
func ephemeralKeyPEM() ([]byte, error) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	der, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		return nil, err
	}
	return pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), nil
}
