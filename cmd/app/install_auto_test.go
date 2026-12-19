package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const autoInstallJSON = `{"host":"pve.lan","dhcp":true,"domain":"example.org","admin":{"username":"beheerder","password_ref":"env:FOSYX_ADMIN_PASSWORD"}}`

// Rechtgezet: de story kiest automatisch het Debian 13-sjabloon; de test verwachtte nog Debian 12.
const autoTmplFile = "debian-13-standard_13.0-1_amd64.tar.zst"

func hostFile(node, storages, bridges, extra string) string {
	return `{"node":"` + node + `","storages":` + storages + `,"bridges":` + bridges + extra + `}`
}

const goodStorage = `[{"name":"local","type":"dir","content":["rootdir","vztmpl"],"free_bytes":107374182400,"active":true}]`

func autoSetup(t *testing.T, host string) (map[string]string, string, string) {
	t.Helper()
	env, dir := installEnv(t)
	if err := os.WriteFile(filepath.Join(dir, "fake-host.json"), []byte(host), 0o600); err != nil {
		t.Fatal(err)
	}
	return env, dir, writeInstallFile(t, "install.json", autoInstallJSON)
}

func TestAutoInstallChoosesAndShowsStepsInOrder(t *testing.T) {
	env, _, path := autoSetup(t, hostFile("pve1", goodStorage, `[{"name":"vmbr0"}]`, `,"100":"running","101":"stopped"`))
	code, out, errs := exec(t, env, "--adapter", "fake", "install", "--config", path, "--yes")
	if code != 0 {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	choice := "keuze: node=pve1 opslag=local bridge=vmbr0 id=102 naam=fosyx-core template=" + autoTmplFile
	for _, want := range []string{choice, "- template downloaden: aangemaakt", "- container aanmaken: aangemaakt",
		"- netwerk controleren: uitgevoerd", "- gezondheidscontrole: uitgevoerd"} {
		if !strings.Contains(out, want) {
			t.Errorf("mist %q in:\n%s", want, out)
		}
	}
	if strings.Index(out, choice) > strings.Index(out, "- template downloaden") ||
		strings.Index(out, "- template downloaden") > strings.Index(out, "- container aanmaken") {
		t.Errorf("volgorde klopt niet:\n%s", out)
	}
	if strings.Index(out, "- gezondheidscontrole") > strings.Index(out, "- host registreren: aangemaakt") {
		t.Errorf("host registreren hoort na de gezondheidscontrole:\n%s", out)
	}
	if strings.Contains(out, "::") || strings.Contains(strings.ToLower(out), "ipv6-adres") {
		t.Errorf("IPv6 in uitvoer:\n%s", out)
	}
}

// Rechtgezet: de sjabloonnaam staat ook in de spec van de container; geteld wordt nu alleen de lijst "templates" (via JSON), niet elke voorkomen van de tekst.
func TestAutoInstallSkipsTemplateThatIsAlreadyOnTheStorage(t *testing.T) {
	extra := `,"templates":["local:vztmpl/` + autoTmplFile + `"]`
	env, dir, path := autoSetup(t, hostFile("pve", goodStorage, `[{"name":"vmbr0"}]`, extra))
	code, out, errs := exec(t, env, "--adapter", "fake", "install", "--config", path, "--yes")
	if code != 0 || !strings.Contains(out, "- template downloaden: overgeslagen (al aanwezig)") || !strings.Contains(out, "id=100") {
		t.Fatalf("code %d, stderr %q, out:\n%s", code, errs, out)
	}
	data, _ := os.ReadFile(filepath.Join(dir, "fake-host.json"))
	var host struct {
		Templates []string `json:"templates"`
	}
	if err := json.Unmarshal(data, &host); err != nil {
		t.Fatalf("fake-host.json: %v\n%s", err, data)
	}
	if len(host.Templates) != 1 || !strings.HasSuffix(host.Templates[0], autoTmplFile) {
		t.Errorf("template is dubbel of weg:\n%s", data)
	}
}

func TestAutoInstallTemplateOnOtherStorageIsDownloaded(t *testing.T) {
	extra := `,"templates":["other:vztmpl/` + autoTmplFile + `"]`
	env, _, path := autoSetup(t, hostFile("pve", goodStorage, `[{"name":"vmbr0"}]`, extra))
	_, out, _ := exec(t, env, "--adapter", "fake", "install", "--config", path, "--yes")
	if !strings.Contains(out, "- template downloaden: aangemaakt") {
		t.Errorf("template moet gedownload worden:\n%s", out)
	}
}

func TestAutoInstallConfigValuesWinOverChoices(t *testing.T) {
	env, _, _ := autoSetup(t, hostFile("pve", goodStorage, `[{"name":"vmbr0"},{"name":"vmbr1"}]`, ""))
	path := writeInstallFile(t, "install.json", `{"host":"pve.lan","bridge":"vmbr1","name":"eigen","dhcp":true,"domain":"example.org","admin":{"username":"beheerder","password_ref":"env:FOSYX_ADMIN_PASSWORD"}}`)
	code, out, errs := exec(t, env, "--adapter", "fake", "install", "--config", path, "--yes")
	if code != 0 || !strings.Contains(out, "bridge=vmbr1") || !strings.Contains(out, "naam=eigen") {
		t.Fatalf("code %d, stderr %q, out:\n%s", code, errs, out)
	}
}

func TestAutoInstallPreflightErrorNamesEveryStorageAndBridgeAndCreatesNothing(t *testing.T) {
	storages := `[{"name":"backup","type":"dir","content":["backup"],"free_bytes":107374182400,"active":true},{"name":"local","type":"dir","content":["rootdir"],"free_bytes":3221225472,"active":true}]`
	host := hostFile("pve", storages, `[{"name":"vmbr1"}]`, "")
	env, dir, path := autoSetup(t, host)
	code, out, errs := exec(t, env, "--adapter", "fake", "install", "--config", path, "--yes")
	if code != 1 || out != "" {
		t.Fatalf("code %d, stdout %q", code, out)
	}
	for _, want := range []string{"opslag backup: geen rootdir", "opslag local: 3 GB vrij, 8 GB nodig", "bridge vmbr0 ontbreekt; aanwezig: vmbr1"} {
		if !strings.Contains(errs, want) {
			t.Errorf("mist %q in %q", want, errs)
		}
	}
	data, _ := os.ReadFile(filepath.Join(dir, "fake-host.json"))
	if string(data) != host {
		t.Errorf("de nephost is gewijzigd:\n%s", data)
	}
}

func TestAutoInstallDatabaseFailureRollsBackThisRunOnly(t *testing.T) {
	host := hostFile("pve", goodStorage, `[{"name":"vmbr0"}]`, `,"100":"running"`)
	env, dir, path := autoSetup(t, host)
	code, out, errs := exec(t, env, "--adapter", "fake", "--scenario", "database-faalt", "install", "--config", path, "--yes")
	if code != 1 || out != "" {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errs)
	}
	for _, want := range []string{"teruggedraaid: container starten", "teruggedraaid: container aanmaken", "teruggedraaid: template downloaden"} {
		if !strings.Contains(errs, want) {
			t.Errorf("mist %q in %q", want, errs)
		}
	}
	if strings.Index(errs, "container starten") > strings.Index(errs, "template downloaden") {
		t.Errorf("terugdraaien moet in omgekeerde volgorde:\n%s", errs)
	}
	data, _ := os.ReadFile(filepath.Join(dir, "fake-host.json"))
	if strings.Contains(string(data), "fosyx-core") || strings.Contains(string(data), autoTmplFile) || !strings.Contains(string(data), `"100"`) {
		t.Errorf("nephost na terugdraaien:\n%s", data)
	}
}

func TestAutoInstallHealthFailureExitsOneAndRollsBack(t *testing.T) {
	env, dir, path := autoSetup(t, hostFile("pve", goodStorage, `[{"name":"vmbr0"}]`, ""))
	code, _, errs := exec(t, env, "--adapter", "fake", "--scenario", "health-faalt", "install", "--config", path, "--yes")
	if code != 1 || !strings.Contains(errs, "gezondheidscontrole") {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	data, _ := os.ReadFile(filepath.Join(dir, "fake-host.json"))
	if strings.Contains(string(data), "fosyx-core") {
		t.Errorf("container is niet opgeruimd:\n%s", data)
	}
}

// Rechtgezet: de naam komt in het JSON-bestand zowel als sleutel als in de spec voor; er wordt nu het aantal containers geteld in plaats van de tekst.
// Sinds de PostgreSQL-stap staan er twee containers: Core en core-db (geen tweede core-db bij de tweede run).
func TestAutoInstallSecondRunReusesContainer(t *testing.T) {
	env, dir, path := autoSetup(t, hostFile("pve", goodStorage, `[{"name":"vmbr0"}]`, ""))
	if code, _, errs := exec(t, env, "--adapter", "fake", "install", "--config", path, "--yes"); code != 0 {
		t.Fatalf("eerste run: %d %q", code, errs)
	}
	code, out, errs := exec(t, env, "--adapter", "fake", "install", "--config", path, "--yes")
	if code != 0 || !strings.Contains(out, "overgeslagen (al klaar)") || strings.Contains(out, "aangemaakt") {
		t.Fatalf("tweede run: %d %q\n%s", code, errs, out)
	}
	containers := hostContainers(t, dir)
	_, core := containers["fosyx-core"]
	_, db := containers["core-db"]
	if len(containers) != 2 || !core || !db {
		t.Errorf("verwacht Core en core-db: %+v", containers)
	}
}

func TestAutoInstallJSONHasChoicesAndStepStatusWithoutPassword(t *testing.T) {
	t.Setenv("FOSYX_ADMIN_PASSWORD", "pw-auto-geheim-3")
	env, _, path := autoSetup(t, hostFile("pve1", goodStorage, `[{"name":"vmbr0"}]`, `,"100":"running"`))
	code, out, errs := exec(t, env, "--adapter", "fake", "--json", "install", "--config", path, "--yes")
	if code != 0 || errs != "" {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	var doc map[string]any
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("json: %v\n%s", err, out)
	}
	want := map[string]any{"node": "pve1", "storage": "local", "bridge": "vmbr0", "vmid": 101.0, "container-id": 101.0, "name": "fosyx-core", "template": autoTmplFile}
	for key, val := range want {
		if doc[key] != val {
			t.Errorf("%s = %v, want %v", key, doc[key], val)
		}
	}
	if steps, _ := doc["stappen"].([]any); len(steps) != 8 {
		t.Errorf("stappen: %v", doc["stappen"])
	}
	// Rechtgezet: het slotoverzicht heeft bewust het veld must_change_password en de tekst "wachtwoord admin"; verboden is een veld "password" of het ingevoerde wachtwoord.
	if strings.Contains(out, "pw-auto-geheim-3") || strings.Contains(strings.ToLower(out), "\"password\"") {
		t.Errorf("wachtwoord in JSON:\n%s", out)
	}
}

func TestAutoInstallAsksNoQuestionsWithYes(t *testing.T) {
	env, _, path := autoSetup(t, hostFile("pve", goodStorage, `[{"name":"vmbr0"}]`, ""))
	code, out, _ := execIn(t, env, devNull(t), "--adapter", "fake", "install", "--config", path, "--yes")
	if code != 0 || strings.Contains(out, "?") {
		t.Fatalf("code %d:\n%s", code, out)
	}
}
