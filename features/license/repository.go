package license

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// Repository bewaart de licentiesleutel in tabel license (SQLite, ?-placeholders).
type Repository struct{ db *sql.DB }

// NewRepository gebruikt een gemigreerde database die de aanroeper sluit.
func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

// Save vervangt de opgeslagen sleutel (tenant 'default').
func (r *Repository) Save(ctx context.Context, key string) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO license (tenant_id, license_key, created_at) VALUES ('default', ?, ?)
		 ON CONFLICT (tenant_id) DO UPDATE SET license_key = excluded.license_key, created_at = excluded.created_at`,
		key, time.Now().UTC().Format(time.RFC3339))
	if err != nil {
		return fmt.Errorf("%w: %v", ErrStore, err)
	}
	return nil
}

// Load geeft de opgeslagen sleutel, of ErrNoLicense.
func (r *Repository) Load(ctx context.Context) (string, error) {
	var key string
	err := r.db.QueryRowContext(ctx, `SELECT license_key FROM license WHERE tenant_id = 'default'`).Scan(&key)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNoLicense
	}
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrStore, err)
	}
	return key, nil
}

// Active leest en verifieert de opgeslagen sleutel met de publieke sleutel pubHex. Nil-fout = geldige
// licentie; anders de reden (ErrNoLicense, ErrNoPublicKey, ErrSignature, ErrExpired, ...).
func Active(ctx context.Context, r *Repository, pubHex string, now time.Time) (License, error) {
	key, err := r.Load(ctx)
	if err != nil {
		return License{}, err
	}
	pub, err := ParsePublicKey(pubHex)
	if err != nil {
		return License{}, err
	}
	return Verify(key, pub, now)
}
