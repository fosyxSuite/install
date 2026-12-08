package state

// ResolveLogDBPath is ResolveDBPath voor `app install` en `app logs`: een gezette
// DATA_DIR wint van DB_DSN (database = DATA_DIR/app.db). Zonder DATA_DIR geldt
// het gedrag van ResolveDBPath.
func ResolveLogDBPath(env func(string) string) (string, error) {
	if env("DATA_DIR") == "" {
		return ResolveDBPath(env)
	}
	return ResolveDBPath(func(key string) string {
		if key == "DB_DSN" {
			return ""
		}
		return env(key)
	})
}
