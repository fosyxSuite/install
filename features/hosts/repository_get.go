package hosts

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// Get geeft de host met deze naam. Onbekende naam: ErrHostNotFound; databasefout: ErrHostStore.
func (r *Repository) Get(ctx context.Context, name string) (Host, error) {
	var h Host
	err := r.db.QueryRowContext(ctx,
		`SELECT id, naam, adres, poort, auth_type, token_id, secret_name, status FROM hosts WHERE naam = ?`, name).
		Scan(&h.ID, &h.Name, &h.Address, &h.Port, &h.AuthType, &h.TokenID, &h.SecretName, &h.Status)
	if errors.Is(err, sql.ErrNoRows) {
		return Host{}, ErrHostNotFound
	}
	if err != nil {
		return Host{}, fmt.Errorf("%w: %v", ErrHostStore, err)
	}
	return h, nil
}
