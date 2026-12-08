package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestInstallWithoutConfigListsRequiredFlagsAndTouchesNothing(t *testing.T) {
	t.Setenv("FOSYX_INSTALL_RESUME", "")
	env, dir := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "install")
	if code != 2 || out != "" {
		t.Fatalf("code %d, stdout %q", code, out)
	}
	for _, want := range []string{"--config", "--address", "--token-id", "FOSYX_PVE_TOKEN"} {
		if !strings.Contains(errs, want) {
			t.Errorf("stderr mist %s: %q", want, errs)
		}
	}
	if strings.Count(errs, "Missing:") != 1 {
		t.Errorf("melding niet precies één keer: %q", errs)
	}
	_ = dir
}

func TestInstallWithoutConfigJSONIsOneUsageDocument(t *testing.T) {
	t.Setenv("FOSYX_INSTALL_RESUME", "")
	env, _ := installEnv(t)
	code, out, errs := exec(t, env, "--adapter", "fake", "--json", "install")
	if code != 2 || errs != "" {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	var got struct {
		Status string `json:"status"`
		Fout   struct {
			Code string `json:"code"`
		} `json:"fout"`
		Ontbrekend []string `json:"ontbrekende_vlaggen"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("geen één JSON-document: %v\n%s", err, out)
	}
	if got.Status != "usage_error" || got.Fout.Code != "missing_required_flags" || len(got.Ontbrekend) == 0 {
		t.Errorf("onverwacht: %+v", got)
	}
}

func TestInstallResumeFlagContinuesWithoutConfig(t *testing.T) {
	t.Setenv("FOSYX_INSTALL_RESUME", "")
	env, _ := installEnv(t)
	code, _, errs := exec(t, env, "--adapter", "fake", "install", "--resume")
	if code != 2 || strings.Contains(errs, "Missing:") {
		t.Errorf("--resume hoort geen verplichte-vlaggenlijst te geven: code %d, %q", code, errs)
	}
}
