package state

import (
	"path/filepath"
	"testing"
)

func TestResolveLogDBPathDataDirWinsOverDSN(t *testing.T) {
	dir := t.TempDir()
	other := filepath.Join(t.TempDir(), "x.db")
	cases := []struct {
		name string
		env  map[string]string
		want string
	}{
		{"DATA_DIR wint", map[string]string{"DATA_DIR": dir, "DB_DSN": "sqlite:" + other}, filepath.Join(dir, "app.db")},
		{"alleen DSN", map[string]string{"DB_DSN": "sqlite:" + other}, other},
		{"alleen DATA_DIR", map[string]string{"DATA_DIR": dir}, filepath.Join(dir, "app.db")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ResolveLogDBPath(func(k string) string { return tc.env[k] })
			if err != nil || got != tc.want {
				t.Fatalf("got %q, %v; want %q", got, err, tc.want)
			}
		})
	}
}
