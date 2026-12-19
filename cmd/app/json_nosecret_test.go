package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// walkKeys geeft alle sleutelnamen (recursief) uit een JSON-waarde.
func walkKeys(v any, keys *[]string) {
	switch x := v.(type) {
	case map[string]any:
		for k, val := range x {
			*keys = append(*keys, k)
			walkKeys(val, keys)
		}
	case []any:
		for _, val := range x {
			walkKeys(val, keys)
		}
	}
}

// Rechtgezet: "token_id" (de naam van het Proxmox-token, vereist door de registratietest) en
// "must_change_password" (een boolean-vlag zonder waarde van een wachtwoord) zijn geen geheimen;
// ze staan nu op een toegestane lijst. Echte geheimen blijven verboden via de waardecontrole hieronder.
var nonSecretJSONKeys = map[string]bool{
	"token_id":             true,
	"must_change_password": true,
}

func TestInstallJSONHasNoSecretFieldsOrValues(t *testing.T) {
	t.Setenv("FOSYX_ADMIN_PASSWORD", verifySecret)
	path := writeInstallFile(t, "install.json", verifyConfig)
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "install", "--config", path, "--yes", "--json")
	if code != 0 {
		t.Fatalf("code %d: %s", code, errs)
	}
	if strings.Count(out, verifySecret) != 0 || strings.Count(errs, verifySecret) != 0 {
		t.Fatal("wachtwoord in uitvoer")
	}
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		var v any
		if json.Unmarshal([]byte(line), &v) != nil {
			continue
		}
		var keys []string
		walkKeys(v, &keys)
		for _, k := range keys {
			l := strings.ToLower(k)
			if nonSecretJSONKeys[l] {
				continue
			}
			for _, bad := range []string{"password", "wachtwoord", "token", "secret", "key", "sleutel"} {
				if strings.Contains(l, bad) {
					t.Errorf("JSON-veld %q lijkt een geheim", k)
				}
			}
		}
	}
}
