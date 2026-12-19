package cli

import (
	"context"
	"errors"
	"testing"

	"fosyxinstaller/features/installer"
)

func TestWithLocalRegisterSyncsOnlyAfterSuccess(t *testing.T) {
	calls := 0
	sync := func(context.Context) error { calls++; return nil }
	ok := installer.Step{Name: "x", Run: func(context.Context) (installer.Created, error) { return installer.Created{}, nil }}
	if _, err := withLocalRegister(ok, sync).Run(context.Background()); err != nil || calls != 1 {
		t.Fatalf("succes: %v, calls=%d", err, calls)
	}
	bad := installer.Step{Name: "x", Run: func(context.Context) (installer.Created, error) {
		return installer.Created{}, errors.New("boem")
	}}
	if _, err := withLocalRegister(bad, sync).Run(context.Background()); err == nil || calls != 1 {
		t.Fatalf("mislukt: %v, calls=%d", err, calls)
	}
}

func TestWithLocalRegisterSyncErrorFailsStep(t *testing.T) {
	ok := installer.Step{Name: "x", Run: func(context.Context) (installer.Created, error) { return installer.Created{}, nil }}
	sync := func(context.Context) error { return errors.New("db weg") }
	if _, err := withLocalRegister(ok, sync).Run(context.Background()); err == nil {
		t.Fatal("fout verwacht")
	}
}
