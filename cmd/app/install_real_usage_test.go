package main

import (
	"encoding/json"
	"strings"
	"testing"
)

const realUsageMsg = "voor --adapter real zijn --address, --token-id en de omgevingsvariabele FOSYX_PVE_TOKEN nodig (of gebruik --adapter fake)"

// Elk van de drie verbindingsgegevens die ontbreekt is verkeerd gebruik: exitcode 2,
// de bestaande melding, geen paniek en niets op de host.
func TestInstallRealMissingAnyConnectionDetailIsExit2(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	cases := map[string]struct {
		args  []string
		token string
	}{
		"alles weg":    {nil, ""},
		"alleen adres": {[]string{"--token-id", "root@pam!fosyx"}, "abc"},
		"alleen id":    {[]string{"--address", "127.0.0.1"}, "abc"},
		"alleen token": {[]string{"--address", "127.0.0.1", "--token-id", "root@pam!fosyx"}, ""},
	}
	for name, tc := range cases {
		env, _ := installEnv(t)
		env["FOSYX_PVE_TOKEN"] = tc.token
		args := append([]string{"--adapter", "real", "install", "--config", path, "--yes"}, tc.args...)
		code, out, errs := exec(t, env, args...)
		if code != 2 || out != "" || !strings.Contains(errs, realUsageMsg) || strings.Contains(errs, "goroutine") {
			t.Errorf("%s: code %d, stdout %q, stderr %q", name, code, out, errs)
		}
		if strings.Contains(errs+out, "abc") && tc.token != "" {
			t.Errorf("%s: token in uitvoer", name)
		}
	}
}

// Met --json: exitcode 2, de melding staat in de foutvelden en stderr is leeg.
func TestInstallRealMissingDetailsJSONIsUsageDocument(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "real", "--json", "install", "--config", path, "--yes")
	if code != 2 || errs != "" {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	var doc struct {
		Status string `json:"status"`
		Error  string `json:"error"`
		Fout   struct {
			Oorzaak string `json:"oorzaak"`
		} `json:"fout"`
	}
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("geen JSON: %v: %q", err, out)
	}
	if doc.Status != "usage_error" || !strings.Contains(doc.Error, realUsageMsg) || !strings.Contains(doc.Fout.Oorzaak, realUsageMsg) {
		t.Errorf("document: %+v", doc)
	}
}

// De nepadapter heeft de verbindingsgegevens niet nodig.
func TestInstallFakeAdapterNeedsNoConnectionDetails(t *testing.T) {
	path := writeInstallFile(t, "install.json", installJSON)
	env, _ := installEnv(t)
	if code, _, errs := exec(t, env, "--adapter", "fake", "install", "--config", path, "--yes"); code != 0 {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
}
