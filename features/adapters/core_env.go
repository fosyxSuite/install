package adapters

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// FakeCoreDBEnvFile is het bestand in DATA_DIR waarin de nep-Core de ontvangen database-omgeving bewaart.
const FakeCoreDBEnvFile = "fake-core-env.json"

// EnvCore omhult een Core en schrijft na een geslaagde StartCore de omgeving
// {"DBDSN": "<dsn>"} naar Dir/fake-core-env.json (0600), zodat een test DB_DSN kan controleren.
// DSN wordt pas bij StartCore bepaald (de database bestaat dan al).
type EnvCore struct {
	Core
	Dir string
	DSN func(ctx context.Context) (string, error)
}

// StartCore start de omhulde Core en legt daarna de omgeving vast.
func (e *EnvCore) StartCore(ctx context.Context, spec CoreSpec) error {
	if err := e.Core.StartCore(ctx, spec); err != nil {
		return err
	}
	dsn, err := e.DSN(ctx)
	if err != nil {
		return fmt.Errorf("DB_DSN bepalen is mislukt: %v", err)
	}
	data, err := json.Marshal(map[string]string{"DBDSN": dsn})
	if err != nil {
		return err
	}
	if err := os.MkdirAll(e.Dir, 0o700); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(e.Dir, FakeCoreDBEnvFile), data, 0o600)
}

// IPv4 geeft het adres van de omhulde Core als die er een heeft.
func (e *EnvCore) IPv4(ctx context.Context) (string, error) {
	if a, ok := e.Core.(CoreAddresser); ok {
		return a.IPv4(ctx)
	}
	return "", fmt.Errorf("deze Core kent geen IPv4-adres")
}
