package plan

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"
)

const (
	upsertPlanSQL = `
		INSERT INTO plan (tenant_id, keuzes, updated_at) VALUES ('default', ?, ?)
		ON CONFLICT (tenant_id) DO UPDATE SET keuzes = excluded.keuzes, updated_at = excluded.updated_at`
	selectPlanSQL = `SELECT keuzes FROM plan WHERE tenant_id = 'default'`
)

// Repository bewaart het ene actieve plan in de lokale SQLite-database.
type Repository struct {
	db  *sql.DB
	now func() time.Time
}

// NewRepository gebruikt een al gemigreerde database die de aanroeper sluit. Nil-klok: time.Now.
func NewRepository(db *sql.DB, now func() time.Time) *Repository {
	if now == nil {
		now = time.Now
	}
	return &Repository{db: db, now: now}
}

// Save vervangt het actieve plan.
func (r *Repository) Save(ctx context.Context, k Keuzes) error {
	data, err := json.Marshal(k)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx, upsertPlanSQL, string(data), r.now().UTC().Format(time.RFC3339Nano))
	return err
}

// Load geeft het actieve plan; ok is false als er geen is.
func (r *Repository) Load(ctx context.Context) (k Keuzes, ok bool, err error) {
	var data string
	err = r.db.QueryRowContext(ctx, selectPlanSQL).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return Keuzes{}, false, nil
	}
	if err != nil {
		return Keuzes{}, false, err
	}
	if err := json.Unmarshal([]byte(data), &k); err != nil {
		return Keuzes{}, false, err
	}
	return k, true, nil
}
