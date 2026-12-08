package main

import (
	"strings"
	"testing"
)

const minimalInstallJSON = `{"host":"pve.lan","storage":"local","bridge":"vmbr0","dhcp":true,"name":"fosyx","domain":"example.org","admin":{"username":"beheerder","password_ref":"env:FOSYX_ADMIN_PASSWORD"}}`

func freshYesRun(t *testing.T, lang string) (int, string, string) {
	t.Helper()
	t.Setenv("FOSYX_ADMIN_PASSWORD", "pw-acceptatie-1")
	path := writeInstallFile(t, "min.json", minimalInstallJSON)
	env, _ := installEnv(t)
	env["APP_LANG"] = lang
	return exec(t, env, "--adapter", "fake", "install", "--config", path, "--yes")
}

func TestFreshYesRunShowsExactlyOneAangemaaktLine(t *testing.T) {
	for _, lang := range []string{"", "nl"} {
		code, out, errs := freshYesRun(t, lang)
		if code != 0 || errs != "" {
			t.Fatalf("lang %q: code %d, stderr %q", lang, code, errs)
		}
		if n := strings.Count(out, "container aanmaken: aangemaakt\n"); n != 1 {
			t.Errorf("lang %q: %d regels 'aangemaakt':\n%s", lang, n, out)
		}
		if strings.Contains(out, "container aanmaken: uitgevoerd") {
			t.Errorf("lang %q: 'uitgevoerd' bij create-container:\n%s", lang, out)
		}
		for _, step := range []string{"container starten", "database inrichten"} {
			if !strings.Contains(out, step+": uitgevoerd") {
				t.Errorf("lang %q: %s niet uitgevoerd:\n%s", lang, step, out)
			}
		}
	}
}

func TestFreshYesRunEnglishSaysCreated(t *testing.T) {
	code, out, errs := freshYesRun(t, "en")
	if code != 0 || errs != "" {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	if strings.Contains(out, "aangemaakt: ") || !strings.Contains(out, ": created\n") {
		t.Errorf("Engelse statustekst:\n%s", out)
	}
}

func TestFreshYesRunEndsWithContainerNameThenURL(t *testing.T) {
	_, out, _ := freshYesRun(t, "")
	i := strings.Index(out, "Fosyx Core is geïnstalleerd in container fosyx.\n")
	if i < 0 || !strings.Contains(out[i:], "https://") {
		t.Errorf("slotregel met URL ontbreekt:\n%s", out)
	}
}

func TestSecondYesRunDoesNotShowAangemaaktAgain(t *testing.T) {
	t.Setenv("FOSYX_ADMIN_PASSWORD", "pw-acceptatie-1")
	path := writeInstallFile(t, "min.json", minimalInstallJSON)
	env, _ := installEnv(t)
	args := []string{"--adapter", "fake", "install", "--config", path, "--yes"}
	if code, _, errs := exec(t, env, args...); code != 0 {
		t.Fatalf("eerste run: code %d, %q", code, errs)
	}
	code, out, errs := exec(t, env, args...)
	if code != 0 || strings.Contains(out, "container aanmaken: aangemaakt") {
		t.Errorf("tweede run: code %d, stderr %q:\n%s", code, errs, out)
	}
}

func TestMissingConfigInEmptyDirIsExit2WithExplanation(t *testing.T) {
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "install", "--yes")
	if code != 2 || out != "" {
		t.Fatalf("code %d, stdout %q", code, out)
	}
	for _, want := range []string{"--config", "--non-interactive"} {
		if !strings.Contains(errs, want) {
			t.Errorf("stderr mist %s: %q", want, errs)
		}
	}
}

func TestFreshYesRunIsIdenticalInNewEmptyDirs(t *testing.T) {
	_, first, _ := freshYesRun(t, "")
	_, second, _ := freshYesRun(t, "")
	if first != second || first == "" {
		t.Errorf("uitvoer verschilt:\n%s\n---\n%s", first, second)
	}
}
