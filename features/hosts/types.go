package hosts

import (
	"context"
	"errors"
)

// Authenticatietypes van een host.
const (
	AuthToken = "token"
	AuthSSH   = "ssh"
)

const (
	MaxHosts         = 1 // community-editie
	DefaultTokenPort = 8006
	DefaultSSHPort   = 22
	StatusUnknown    = "onbekend"
)

var (
	ErrInvalidHost  = errors.New("ongeldige host")
	ErrHostLimit    = errors.New("de community-editie staat één host toe")
	ErrHostExists   = errors.New("er bestaat al een host met deze naam")
	ErrHostNotFound = errors.New("host niet gevonden")
	ErrSecretStore  = errors.New("het geheim van de host kon niet worden opgeslagen of verwijderd")
	ErrHostStore    = errors.New("de host kon niet worden opgeslagen of gelezen")
)

// SecretStore is de versleutelde opslag; *secrets.Repository voldoet hieraan.
type SecretStore interface {
	Set(ctx context.Context, name string, value []byte) error
	Delete(ctx context.Context, name string) error
}

// Host is een geregistreerde host. Het geheim zelf staat hier nooit in.
type Host struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Address    string `json:"address"`
	Port       int    `json:"port"`
	AuthType   string `json:"auth_type"`
	TokenID    string `json:"token_id"`
	SecretName string `json:"secret_name"`
	Status     string `json:"status"`
}

// AddInput is de invoer van Repository.Add. Secret is het API-token-geheim of de SSH-sleutel.
type AddInput struct {
	Name     string
	Address  string
	Port     int
	AuthType string
	TokenID  string
	Secret   []byte
}
