package hosts

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// Repository bewaart hosts in de tabel hosts (kolommen naam, adres, poort, auth_type, token_id,
// secret_name, status, tenant_id) en hun geheimen in een SecretStore.
// SQLite: gebruik ?-placeholders. NOOIT een kolom `name`: de kolom heet `naam`.
// limit is het maximum aantal hosts (0 = MaxHosts); zie WithLimit in limit.go.
type Repository struct {
	db    *sql.DB
	store SecretStore
	limit int
}

// NewRepository gebruikt een gemigreerde database die de aanroeper sluit.
func NewRepository(db *sql.DB, store SecretStore) *Repository {
	return &Repository{db: db, store: store}
}

// Add registreert een host en geeft die terug (met ID, Status StatusUnknown, SecretName = SecretName(naam, type)).
// Volgorde: 1) ValidateHost; 2) bestaat de naam al: ErrHostExists; 3) limitError(aantal hosts): ErrHostLimit
// of ErrLicenseLimit; 4) store.Set(SecretName, in.Secret): bij een fout ErrSecretStore
// (fmt.Errorf("%w: %v", ErrSecretStore, err)) en GEEN rij;
// 5) INSERT van de rij: bij een fout store.Delete(SecretName) (best effort) en ErrHostStore.
// Databasefouten bij 2 en 3 geven ErrHostStore. Het geheim komt in geen enkele fouttekst.
func (r *Repository) Add(ctx context.Context, in AddInput) (Host, error) {
	if err := ValidateHost(in); err != nil {
		return Host{}, err
	}
	var same int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM hosts WHERE naam = ?`, in.Name).Scan(&same); err != nil {
		return Host{}, fmt.Errorf("%w: %v", ErrHostStore, err)
	}
	if same > 0 {
		return Host{}, ErrHostExists
	}
	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM hosts`).Scan(&total); err != nil {
		return Host{}, fmt.Errorf("%w: %v", ErrHostStore, err)
	}
	if err := r.limitError(total); err != nil {
		return Host{}, err
	}
	secretName := SecretName(in.Name, in.AuthType)
	if err := r.store.Set(ctx, secretName, in.Secret); err != nil {
		return Host{}, fmt.Errorf("%w: %v", ErrSecretStore, err)
	}
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO hosts (naam, adres, poort, auth_type, token_id, secret_name, status) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		in.Name, in.Address, in.Port, in.AuthType, in.TokenID, secretName, StatusUnknown)
	if err != nil {
		_ = r.store.Delete(ctx, secretName)
		return Host{}, fmt.Errorf("%w: %v", ErrHostStore, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		_ = r.store.Delete(ctx, secretName)
		return Host{}, fmt.Errorf("%w: %v", ErrHostStore, err)
	}
	return Host{
		ID: id, Name: in.Name, Address: in.Address, Port: in.Port, AuthType: in.AuthType,
		TokenID: in.TokenID, SecretName: secretName, Status: StatusUnknown,
	}, nil
}

// List geeft alle hosts op id-volgorde; nooit nil (lege slice als er geen zijn). Databasefout: ErrHostStore.
func (r *Repository) List(ctx context.Context) ([]Host, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, naam, adres, poort, auth_type, token_id, secret_name, status FROM hosts ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrHostStore, err)
	}
	defer rows.Close()
	list := make([]Host, 0)
	for rows.Next() {
		var h Host
		if err := rows.Scan(&h.ID, &h.Name, &h.Address, &h.Port, &h.AuthType, &h.TokenID, &h.SecretName, &h.Status); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrHostStore, err)
		}
		list = append(list, h)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrHostStore, err)
	}
	return list, nil
}

// Remove verwijdert de host met deze naam en zijn geheim. Onbekende naam: ErrHostNotFound.
// Eerst store.Delete(secret_name van de rij) (fout: ErrSecretStore en de rij blijft, zodat opnieuw proberen kan),
// daarna DELETE van de rij (fout: ErrHostStore).
func (r *Repository) Remove(ctx context.Context, name string) error {
	var secretName string
	err := r.db.QueryRowContext(ctx, `SELECT secret_name FROM hosts WHERE naam = ?`, name).Scan(&secretName)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrHostNotFound
	}
	if err != nil {
		return fmt.Errorf("%w: %v", ErrHostStore, err)
	}
	if err := r.store.Delete(ctx, secretName); err != nil {
		return fmt.Errorf("%w: %v", ErrSecretStore, err)
	}
	if _, err := r.db.ExecContext(ctx, `DELETE FROM hosts WHERE naam = ?`, name); err != nil {
		return fmt.Errorf("%w: %v", ErrHostStore, err)
	}
	return nil
}
