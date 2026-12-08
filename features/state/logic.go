package state

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ParseDSN geeft het ongewijzigde bestandspad na het verplichte sqlite:-voorvoegsel.
func ParseDSN(dsn string) (string, error) {
	path, ok := strings.CutPrefix(dsn, "sqlite:")
	if !ok || path == "" {
		return "", fmt.Errorf("ongeldige DB_DSN. Gebruik sqlite:<pad> met een bestandspad")
	}
	return path, nil
}

// ResolveDBPath kiest DB_DSN, DATA_DIR/app.db of app/app.db onder de
// gebruikersconfiguratiemap. Het maakt de bovenliggende map aan.
func ResolveDBPath(env func(string) string) (string, error) {
	var path string
	if dsn := env("DB_DSN"); dsn != "" {
		var err error
		path, err = ParseDSN(dsn)
		if err != nil {
			return "", err
		}
	} else {
		dir := env("DATA_DIR")
		if dir == "" {
			configDir, err := os.UserConfigDir()
			if err != nil {
				return "", fmt.Errorf("gebruikersconfiguratiemap bepalen is mislukt. Stel DATA_DIR in: %w", err)
			}
			dir = filepath.Join(configDir, "app")
		}
		path = filepath.Join(dir, "app.db")
	}

	// Het absolute pad wordt door SQLite als bestandspad geopend.
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("databasepad bepalen is mislukt. Controleer DB_DSN en DATA_DIR: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(absolutePath), 0o700); err != nil {
		return "", fmt.Errorf("databasemap aanmaken is mislukt. Controleer het pad en de schrijfrechten: %w", err)
	}
	return absolutePath, nil
}

// FormatStatus geeft een Nederlandse samenvatting van het aantal installaties.
func FormatStatus(n int) string {
	switch n {
	case 0:
		return "geen installaties"
	case 1:
		return "1 installatie"
	default:
		return fmt.Sprintf("%d installaties", n)
	}
}

// StatusJSON geeft bij nul een lege installatielijst en anders het aantal.
func StatusJSON(n int) string {
	if n == 0 {
		return `{"installaties":[]}`
	}
	return fmt.Sprintf(`{"aantal":%d}`, n)
}
