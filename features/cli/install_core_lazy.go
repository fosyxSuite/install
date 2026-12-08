package cli

import (
	"context"

	"fosyxinstaller/features/adapters"
)

// lazyCore bouwt de echte Core-adapter pas als hij nodig is. Het databasewachtwoord bestaat
// namelijk pas nadat stap 'database' draaide, en de DSN heeft dat nodig.
type lazyCore struct {
	build func() (adapters.Core, error)
	core  adapters.Core
}

func (l *lazyCore) ensure() error {
	if l.core != nil {
		return nil
	}
	c, err := l.build()
	if err != nil {
		return err
	}
	l.core = c
	return nil
}

func (l *lazyCore) StartCore(ctx context.Context, spec adapters.CoreSpec) error {
	if err := l.ensure(); err != nil {
		return err
	}
	return l.core.StartCore(ctx, spec)
}

func (l *lazyCore) CreateAdmin(ctx context.Context, user, password string) error {
	if err := l.ensure(); err != nil {
		return err
	}
	return l.core.CreateAdmin(ctx, user, password)
}

func (l *lazyCore) Health(ctx context.Context) error {
	if err := l.ensure(); err != nil {
		return err
	}
	return l.core.Health(ctx)
}
