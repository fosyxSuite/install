package hostkeys

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

const (
	selectKeyQuery = `SELECT fingerprint FROM host_keys WHERE tenant_id = 'default' AND name = ?`
	upsertKeyQuery = `
		INSERT INTO host_keys (tenant_id, name, fingerprint, created_at)
		VALUES ('default', ?, ?, ?)
		ON CONFLICT (tenant_id, name) DO UPDATE SET fingerprint = excluded.fingerprint`
)

// Repository bewaart bevestigde hostsleutels in de lokale SQLite-database.
type Repository struct {
	db  *sql.DB
	now func() time.Time
}

// NewRepository gebruikt een al gemigreerde database die de aanroeper sluit.
// Een nil-klok gebruikt time.Now.
func NewRepository(db *sql.DB, now func() time.Time) *Repository {
	if now == nil {
		now = time.Now
	}
	return &Repository{db: db, now: now}
}

// Get geeft de bewaarde vingerafdruk van een host; ok is false als er geen is.
func (r *Repository) Get(ctx context.Context, name string) (fingerprint string, ok bool, err error) {
	err = r.db.QueryRowContext(ctx, selectKeyQuery, name).Scan(&fingerprint)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return fingerprint, true, nil
}

// Save bewaart (of vervangt) de vingerafdruk van een host.
func (r *Repository) Save(ctx context.Context, name, fingerprint string) error {
	_, err := r.db.ExecContext(ctx, upsertKeyQuery, name, fingerprint, r.now().UTC().Format(time.RFC3339Nano))
	return err
}
