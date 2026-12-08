package cli

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"fosyxinstaller/features/installer"
)

const dbCause = "database kon niet worden ingericht"

func failedDatabaseResult() installer.RunResult {
	return installer.RunResult{
		FailedStep: "database", RolledBack: true, Err: errors.New("stap database mislukt"),
		Steps: []installer.StepResult{
			{Name: "create-container", Status: installer.StatusRolledBack},
			{Name: "start-container", Status: installer.StatusRolledBack},
			{Name: "database", Status: installer.StatusFailed, Error: "step failed: stap database: " + dbCause},
		},
	}
}

func TestBuildLXCSpec(t *testing.T) {
	cfg := validInstallConfig()
	spec := buildLXCSpec(cfg)
	if spec.VMID != installVMID || spec.Hostname != "fosyx" || spec.Storage != "local-lvm" ||
		spec.Bridge != "vmbr0" || spec.IPConfig != "dhcp" || spec.Template != installTemplate {
		t.Errorf("spec = %+v", spec)
	}
	cfg.DHCP, cfg.IP = false, " 192.168.1.50/24 "
	if got := buildLXCSpec(cfg).IPConfig; got != "192.168.1.50/24" {
		t.Errorf("statisch ip = %q", got)
	}
}

func TestFormatInstallFailureNamesStepCauseAndNextStep(t *testing.T) {
	for _, lang := range []string{"nl", "en"} {
		t.Run(lang, func(t *testing.T) {
			msg := translations(lang)
			lines := strings.Split(formatInstallFailure(failedDatabaseResult(), 100, "fosyx", msg), "\n")
			if len(lines) != 4 {
				t.Fatalf("verwacht 4 regels, kreeg %d: %q", len(lines), lines)
			}
			wantWhat := fmt.Sprintf(msg["installWhat"], "database", msg["step.database"])
			if lines[0] != wantWhat {
				t.Errorf("regel 1 = %q, verwacht %q", lines[0], wantWhat)
			}
			if want := fmt.Sprintf(msg["installWhy"], dbCause); lines[1] != want {
				t.Errorf("regel 2 = %q, verwacht %q", lines[1], want)
			}
			wantNext := fmt.Sprintf(msg["installNext"], strings.ReplaceAll(msg["next.database"], "{vmid}", "100"))
			if lines[2] != wantNext || !strings.Contains(lines[2], "container 100") || !strings.Contains(lines[2], "--yes") {
				t.Errorf("regel 3 = %q, verwacht %q", lines[2], wantNext)
			}
			if lines[3] != msg["installClean"] {
				t.Errorf("regel 4 = %q", lines[3])
			}
			if strings.Contains(strings.ToLower(strings.Join(lines, "\n")), "terugdraai") || strings.Contains(strings.Join(lines, "\n"), "step failed") {
				t.Errorf("melding bevat verboden tekst: %q", lines)
			}
		})
	}
}

func TestFormatInstallFailureVariants(t *testing.T) {
	msg := translations("nl")
	t.Run("andere stap met eigen vervolgstap", func(t *testing.T) {
		res := installer.RunResult{FailedStep: "create-container", Steps: []installer.StepResult{
			{Name: "create-container", Status: installer.StatusFailed, Error: "container 100 bestaat al"},
		}}
		lines := strings.Split(formatInstallFailure(res, 100, "fosyx", msg), "\n")
		if lines[1] != "Oorzaak: container 100 bestaat al" || !strings.Contains(lines[2], "container-id 100") {
			t.Errorf("regels = %q", lines)
		}
	})
	t.Run("onbekende stap en lege oorzaak", func(t *testing.T) {
		res := installer.RunResult{FailedStep: "boom", Steps: []installer.StepResult{{Name: "boom", Status: installer.StatusFailed}}}
		lines := strings.Split(formatInstallFailure(res, 100, "fosyx", msg), "\n")
		if !strings.Contains(lines[0], `"boom"`) || lines[1] != "Oorzaak: onbekend" || lines[2] != "Wat nu: "+msg["next.default"] {
			t.Errorf("regels = %q", lines)
		}
	})
	t.Run("terugdraaien mislukt: geen schoon-regel", func(t *testing.T) {
		res := failedDatabaseResult()
		res.Steps[0] = installer.StepResult{Name: "create-container", Status: installer.StatusRollbackFailed, RollbackError: "geweigerd"}
		got := formatInstallFailure(res, 100, "fosyx", msg)
		if n := len(strings.Split(got, "\n")); n != 3 || strings.Contains(got, msg["installClean"]) {
			t.Errorf("verwacht 3 regels zonder schoon-regel: %q", got)
		}
	})
}

func TestFormatRollbackWarning(t *testing.T) {
	msg := translations("nl")
	if got := formatRollbackWarning(failedDatabaseResult(), 100, "fosyx", msg); got != "" {
		t.Errorf("zonder mislukte opruiming verwacht leeg, kreeg %q", got)
	}

	res := failedDatabaseResult()
	res.Steps[0] = installer.StepResult{Name: "create-container", Status: installer.StatusRollbackFailed, RollbackError: "verwijderen geweigerd"}
	res.Steps[1] = installer.StepResult{Name: "start-container", Status: installer.StatusRollbackFailed, RollbackError: "stoppen geweigerd"}
	lines := strings.Split(formatRollbackWarning(res, 100, "fosyx", msg), "\n")
	want := []string{
		msg["warnHeading"],
		"  - verwijder container 100 handmatig (naam: fosyx) op de Proxmox-host: pct stop 100 en daarna pct destroy 100.",
		"    Reden: verwijderen geweigerd",
		"  - controleer container 100 (fosyx) en stop hem handmatig op de Proxmox-host: pct stop 100.",
		"    Reden: stoppen geweigerd",
	}
	if !slices.Equal(lines, want) {
		t.Errorf("waarschuwing = %q\nverwacht   %q", lines, want)
	}
	if lines[0] != "Waarschuwing: terugdraaien mislukt. Handmatig opruimen is nodig:" {
		t.Errorf("kop = %q", lines[0])
	}

	res = installer.RunResult{Steps: []installer.StepResult{{Name: "x", Status: installer.StatusRollbackFailed, RollbackError: "kapot"}}}
	got := formatRollbackWarning(res, 7, "n", msg)
	if !strings.Contains(got, "stap x handmatig") || !strings.Contains(got, "container 7") || strings.Contains(got, "{") {
		t.Errorf("standaardinstructie = %q", got)
	}
}

func TestFormatRollbackWarningHasReadableReasonAndEnglishHeading(t *testing.T) {
	res := failedDatabaseResult()
	res.Steps[0] = installer.StepResult{
		Name: "create-container", Status: installer.StatusRollbackFailed,
		RollbackError: "step failed: stap delete: container kon niet worden verwijderd",
	}
	got := formatRollbackWarning(res, 100, "fosyx", translations("nl"))
	if !strings.Contains(got, "    Reden: container kon niet worden verwijderd") || strings.Contains(got, "step failed") {
		t.Errorf("reden is niet leesbaar: %q", got)
	}
	en := formatRollbackWarning(res, 100, "fosyx", translations("en"))
	if !strings.HasPrefix(en, "Warning: rollback failed") || !strings.Contains(en, "remove container 100 by hand") {
		t.Errorf("Engelse waarschuwing = %q", en)
	}
}

func TestPlainCause(t *testing.T) {
	for in, want := range map[string]string{
		"step failed: stap delete: geweigerd":   "geweigerd",
		"step failed: stap x: a: b":             "a: b",
		"  gewone tekst  ":                      "gewone tekst",
		"step failed: stap zonder dubbele punt": "step failed: stap zonder dubbele punt",
		"":                                      "",
	} {
		if got := plainCause(in); got != want {
			t.Errorf("plainCause(%q) = %q, verwacht %q", in, got, want)
		}
	}
}

func TestConfigSecrets(t *testing.T) {
	env := map[string]string{"FOSYX_ADMIN_PASSWORD": "pw-uit-omgeving", installMasterKeyEnv: "hoofdsleutel"}
	getenv := func(k string) string { return env[k] }
	readFile := func(path string) ([]byte, error) {
		if path == "/geheim.txt" {
			return []byte("  pw-uit-bestand\n"), nil
		}
		return nil, errors.New("niet gevonden")
	}
	for _, tc := range []struct {
		name, ref string
		want      []string
	}{
		{"env", "env:FOSYX_ADMIN_PASSWORD", []string{"pw-uit-omgeving", "hoofdsleutel"}},
		{"bestand", "file:/geheim.txt", []string{"pw-uit-bestand", "hoofdsleutel"}},
		{"bestand onleesbaar", "file:/weg.txt", []string{"hoofdsleutel"}},
		{"env leeg", "env:LEEG", []string{"hoofdsleutel"}},
		{"secret wordt niet ontsleuteld", "secret:core", []string{"hoofdsleutel"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := validInstallConfig()
			cfg.Admin.PasswordRef = tc.ref
			if got := configSecrets(cfg, getenv, readFile); !slices.Equal(got, tc.want) {
				t.Errorf("configSecrets = %q, verwacht %q", got, tc.want)
			}
		})
	}

	env[installMasterKeyEnv] = "pw-uit-omgeving"
	cfg := validInstallConfig()
	if got := configSecrets(cfg, getenv, readFile); !slices.Equal(got, []string{"pw-uit-omgeving"}) {
		t.Errorf("dubbelen niet samengevoegd: %q", got)
	}
}

func TestInstallMessagesCoverEveryStep(t *testing.T) {
	for _, lang := range []string{"nl", "en"} {
		msg := translations(lang)
		for _, step := range []string{installer.StepCreateContainer, installer.StepStartContainer, installer.StepDatabase} {
			for _, prefix := range []string{"step.", "next."} {
				if strings.TrimSpace(msg[prefix+step]) == "" {
					t.Errorf("%s: sleutel %q ontbreekt", lang, prefix+step)
				}
			}
		}
		for _, step := range []string{installer.StepCreateContainer, installer.StepStartContainer} {
			if strings.TrimSpace(msg["warn."+step]) == "" {
				t.Errorf("%s: sleutel warn.%s ontbreekt", lang, step)
			}
		}
	}
}

func TestInstallHelpListsScenarios(t *testing.T) {
	for _, lang := range []string{"nl", "en"} {
		opts := translations(lang)["installOptions"]
		for _, want := range []string{"terugdraaien-faalt", "rollback-faalt", "database-faalt"} {
			if !strings.Contains(opts, want) {
				t.Errorf("%s: helptekst noemt %q niet", lang, want)
			}
		}
	}
}
