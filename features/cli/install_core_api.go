package cli

import "os"

// coreAPIEnv is de omgevingsvariabele die de basis-URL van de Core-releasebron overschrijft.
const coreAPIEnv = "FOSYX_CORE_API_BASE"

// legacyCoreAPIEnv is de oudere naam; blijft werken als terugval.
const legacyCoreAPIEnv = "FOSYX_GITHUB_API"

// coreAPIBase geeft de basis-URL van de releasebron: FOSYX_CORE_API_BASE, anders
// FOSYX_GITHUB_API, anders "" (NewGitHubReleases kiest dan adapters.CoreAPIBase).
func coreAPIBase(getenv func(string) string) string {
	if v := getenv(coreAPIEnv); v != "" {
		return v
	}
	return getenv(legacyCoreAPIEnv)
}

// osCoreAPIBase is coreAPIBase op de echte omgeving.
func osCoreAPIBase() string { return coreAPIBase(os.Getenv) }
