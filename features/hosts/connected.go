package hosts

import (
	"context"
	"fmt"
)

// StatusConnected is de status van een host die Core als verbonden toont.
const StatusConnected = "verbonden"

// ConnectedSpec beschrijft de Proxmox-host die de installer in Core registreerde.
// Er is bewust geen geheimveld: het tokengeheim gaat alleen naar Core.
type ConnectedSpec struct {
	Name    string
	Address string
	Port    int    // 0 = DefaultTokenPort
	TokenID string // bv. root@pam!fosyx-core
}

// SetStatus zet de status van de host met deze naam. Onbekende naam: ErrHostNotFound.
// Databasefout: ErrHostStore.
func (r *Repository) SetStatus(ctx context.Context, name, status string) error {
	res, err := r.db.ExecContext(ctx, `UPDATE hosts SET status = ? WHERE naam = ?`, status, name)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrHostStore, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("%w: %v", ErrHostStore, err)
	}
	if n == 0 {
		return ErrHostNotFound
	}
	return nil
}

// FindMatch geeft de eerste host met dezelfde naam of hetzelfde adres.
func FindMatch(list []Host, name, address string) (Host, bool) {
	for _, h := range list {
		if h.Name == name || h.Address == address {
			return h, true
		}
	}
	return Host{}, false
}

// setConnected zet de status van h op 'verbonden' en geeft h terug.
func (r *Repository) setConnected(ctx context.Context, h Host) (Host, error) {
	if err := r.SetStatus(ctx, h.Name, StatusConnected); err != nil {
		return Host{}, err
	}
	h.Status = StatusConnected
	return h, nil
}

// EnsureConnected zorgt voor precies één record voor de host met status 'verbonden'.
// Bestaat er een record met dezelfde naam of hetzelfde adres, dan wordt alleen de status
// bijgewerkt. Is de limiet bereikt en staat er precies één ander record (CE), dan geldt
// dat als het record van deze host: alleen de status wordt bijgewerkt. Anders wordt er
// één gemaakt (auth 'token', zonder geheim; secret_name leeg).
func (r *Repository) EnsureConnected(ctx context.Context, spec ConnectedSpec) (Host, error) {
	list, err := r.List(ctx)
	if err != nil {
		return Host{}, err
	}
	if h, ok := FindMatch(list, spec.Name, spec.Address); ok {
		return r.setConnected(ctx, h)
	}
	if limErr := r.limitError(len(list)); limErr != nil {
		if len(list) == 1 {
			return r.setConnected(ctx, list[0])
		}
		return Host{}, limErr
	}
	port := spec.Port
	if port == 0 {
		port = DefaultTokenPort
	}
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO hosts (naam, adres, poort, auth_type, token_id, secret_name, status) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		spec.Name, spec.Address, port, AuthToken, spec.TokenID, "", StatusConnected)
	if err != nil {
		return Host{}, fmt.Errorf("%w: %v", ErrHostStore, err)
	}
	id, _ := res.LastInsertId()
	return Host{ID: id, Name: spec.Name, Address: spec.Address, Port: port, AuthType: AuthToken,
		TokenID: spec.TokenID, Status: StatusConnected}, nil
}
