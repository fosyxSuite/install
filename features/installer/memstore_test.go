package installer

import (
	"context"

	"fosyxinstaller/features/secrets"
)

type memStore struct {
	pw      map[string]string
	deleted []string
}

func newMemStore() *memStore { return &memStore{pw: map[string]string{}} }

func (m *memStore) SetDBPassword(_ context.Context, id, p string) error {
	m.pw[id] = p
	return nil
}

func (m *memStore) GetDBPassword(_ context.Context, id string) (string, error) {
	p, ok := m.pw[id]
	if !ok {
		return "", secrets.ErrSecretNotFound
	}
	return p, nil
}

func (m *memStore) Delete(_ context.Context, name string) error {
	m.deleted = append(m.deleted, name)
	for id := range m.pw {
		if n, _ := secrets.DBPasswordSecretName(id); n == name {
			delete(m.pw, id)
		}
	}
	return nil
}
