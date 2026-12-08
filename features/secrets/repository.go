package secrets

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

const (
	upsertSecretSQL = `
		INSERT INTO secrets (name, ciphertext, created_at)
		VALUES (?, ?, ?)
		ON CONFLICT (name) DO UPDATE SET ciphertext = excluded.ciphertext`
	listSecretMetadataSQL = `
		SELECT name, created_at FROM secrets ORDER BY name`
	selectSecretCiphertextSQL = `
		SELECT ciphertext FROM secrets WHERE name = ?`
)

// Repository bewaart geheimen voor de standaardtenant in de lokale SQLite-database.
type Repository struct {
	db      *sql.DB
	service *Service
	now     func() time.Time
}

// NewRepository gebruikt een al gemigreerde database die de aanroeper sluit.
// Een nil-klok gebruikt time.Now.
func NewRepository(db *sql.DB, service *Service, now func() time.Time) *Repository {
	if now == nil {
		now = time.Now
	}
	return &Repository{db: db, service: service, now: now}
}

// Set versleutelt de waarde vóór opslag en behoudt bij overschrijven de oorspronkelijke aanmaakdatum.
func (r *Repository) Set(ctx context.Context, name string, value []byte) error {
	if err := ValidateName(name); err != nil {
		return err
	}
	ciphertext, err := r.service.Encrypt(value)
	if err != nil {
		return err
	}

	createdAt := r.now().UTC().Format(time.RFC3339Nano)
	if _, err := r.db.ExecContext(ctx, upsertSecretSQL, name, ciphertext, createdAt); err != nil {
		return errWriteSecret
	}
	return nil
}

// List leest uitsluitend metadata in naamvolgorde en geeft aanmaakdatums in UTC terug.
func (r *Repository) List(ctx context.Context) ([]SecretMetadata, error) {
	rows, err := r.db.QueryContext(ctx, listSecretMetadataSQL)
	if err != nil {
		return nil, errListSecrets
	}
	defer rows.Close()

	items := make([]SecretMetadata, 0)
	for rows.Next() {
		var item SecretMetadata
		var createdAt string
		if err := rows.Scan(&item.Name, &createdAt); err != nil {
			return nil, errListSecrets
		}
		parsed, err := time.Parse(time.RFC3339Nano, createdAt)
		if err != nil {
			return nil, errListSecrets
		}
		item.CreatedAt = parsed.UTC()
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, errListSecrets
	}
	return items, nil
}

// Reveal geeft interne Go-aanroepers de oorspronkelijke bytes en meldt een ontbrekende rij met ErrSecretNotFound.
func (r *Repository) Reveal(ctx context.Context, name string) ([]byte, error) {
	if err := ValidateName(name); err != nil {
		return nil, err
	}

	var ciphertext []byte
	err := r.db.QueryRowContext(ctx, selectSecretCiphertextSQL, name).Scan(&ciphertext)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrSecretNotFound
	}
	if err != nil {
		return nil, errReadSecret
	}
	return r.service.Decrypt(ciphertext)
}
