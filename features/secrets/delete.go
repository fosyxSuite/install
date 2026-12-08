package secrets

import (
	"context"
	"errors"
)

const deleteSecretSQL = `DELETE FROM secrets WHERE name = ?`

var errDeleteSecret = errors.New("het geheim kon niet worden verwijderd")

// Delete verwijdert het geheim met deze naam. Een niet-bestaand geheim is geen fout (idempotent).
func (r *Repository) Delete(ctx context.Context, name string) error {
	if err := ValidateName(name); err != nil {
		return err
	}
	if _, err := r.db.ExecContext(ctx, deleteSecretSQL, name); err != nil {
		return errDeleteSecret
	}
	return nil
}
