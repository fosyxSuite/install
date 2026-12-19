package installer

import "context"

// PasswordStore is wat de stap core-db van de geheimenopslag nodig heeft
// (*secrets.Repository voldoet eraan: SetDBPassword, GetDBPassword, Delete).
// GetDBPassword geeft secrets.ErrSecretNotFound als er nog geen wachtwoord is.
type PasswordStore interface {
	SetDBPassword(ctx context.Context, installationID, password string) error
	GetDBPassword(ctx context.Context, installationID string) (string, error)
	Delete(ctx context.Context, name string) error
}
