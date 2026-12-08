package cli

import "fmt"

type licenseEntry struct {
	Module  string `json:"module"`
	Version string `json:"version"`
	License string `json:"license"`
}

// licenseEntries zijn de ingebouwde afhankelijkheden (zie go.mod).
func licenseEntries() []licenseEntry {
	return []licenseEntry{
		{"github.com/jmoiron/sqlx", "v1.4.0", "MIT"},
		{"golang.org/x/crypto", "v0.31.0", "BSD-3-Clause"},
		{"golang.org/x/sys", "v0.30.0", "BSD-3-Clause"},
		{"modernc.org/sqlite", "v1.36.1", "BSD-3-Clause"},
	}
}

func licensesCommands() []command {
	return []command{{name: "licenses", examples: []string{"app licenses", "app licenses --json"}}}
}

func licensesMessages(lang string) messages {
	if lang == "en" {
		return messages{
			"command.licenses": "show the licenses of the bundled components",
			"usage.licenses":   "app licenses [--json]",
		}
	}
	return messages{
		"command.licenses": "toon de licenties van de ingebouwde onderdelen",
		"usage.licenses":   "app licenses [--json]",
	}
}

func runLicenses(asJSON bool, msg messages, out output) int {
	entries := licenseEntries()
	if asJSON {
		return out.json(struct {
			Licenses []licenseEntry `json:"licenses"`
		}{Licenses: entries})
	}
	text := msg["command.licenses"] + ":\n"
	for _, e := range entries {
		text += fmt.Sprintf("  %s %s  %s\n", e.Module, e.Version, e.License)
	}
	return out.text(text)
}
