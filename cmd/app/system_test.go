package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestSystemDefaultsShowSevenMeasurements(t *testing.T) {
	dir := preflightSetup(t)
	code, out, errs := secretCLI(t, dir, "", "--adapter", "fake", "system", "pve1")
	if code != 0 || errs != "" {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	for _, want := range []string{"cpu", "4 kernen", "geheugen", "8192 MB", "schijf", "100 GB", "netwerk",
		"klok", "0 seconden", "dns", "ok (install.fosyx.com)", "internet"} {
		if !strings.Contains(out, want) {
			t.Errorf("mist %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "fout") || strings.Contains(out+errs+readSecretLog(t, dir), hostTestSecret) {
		t.Errorf("fout of geheim in:\n%s", out)
	}
}

func systemJSON(t *testing.T, dir string, args ...string) (int, map[string]any, string) {
	t.Helper()
	code, out, errs := secretCLI(t, dir, "", args...)
	var m map[string]any
	if err := json.Unmarshal([]byte(out), &m); err != nil {
		t.Fatalf("geen JSON (%v): code %d %q %q", err, code, out, errs)
	}
	return code, m, errs
}

func TestSystemJSONDefaults(t *testing.T) {
	dir := preflightSetup(t)
	code, m, errs := systemJSON(t, dir, "--adapter", "fake", "system", "pve1", "--json")
	if code != 0 || errs != "" {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	want := map[string]any{"cpu_cores": 4.0, "memory_mb": 8192.0, "disk_free_gb": 100.0, "network_ok": true,
		"clock_skew_seconds": 0.0, "dns_ok": true, "dns_name": "install.fosyx.com", "internet_ok": true,
		"cpu_error": "", "memory_error": "", "disk_error": "", "network_error": "", "clock_error": "",
		"dns_error": "", "internet_error": ""}
	for k, v := range want {
		if m[k] != v {
			t.Errorf("%s = %v, verwacht %v", k, m[k], v)
		}
	}
}

func TestSystemJSONGlobalFlagAlsoWorks(t *testing.T) {
	dir := preflightSetup(t)
	code, m, _ := systemJSON(t, dir, "--adapter", "fake", "--json", "system", "pve1")
	if code != 0 || m["cpu_cores"] != 4.0 {
		t.Fatalf("code %d %v", code, m)
	}
}

func TestSystemMemoryOverride(t *testing.T) {
	dir := preflightSetup(t)
	t.Setenv("APP_FAKE_MEMORY_MB", "2048")
	code, out, errs := secretCLI(t, dir, "", "--adapter", "fake", "system", "pve1")
	if code != 0 || errs != "" || !strings.Contains(out, "2048 MB") || !strings.Contains(out, "4 kernen") {
		t.Fatalf("code %d %q %q", code, out, errs)
	}
	code, m, _ := systemJSON(t, dir, "--adapter", "fake", "system", "pve1", "--json")
	if code != 0 || m["memory_mb"] != 2048.0 || m["disk_free_gb"] != 100.0 || m["clock_skew_seconds"] != 0.0 {
		t.Fatalf("code %d %v", code, m)
	}
}

func TestSystemClockSkewOverride(t *testing.T) {
	dir := preflightSetup(t)
	t.Setenv("APP_FAKE_CLOCK_SKEW_SEC", "90")
	code, out, errs := secretCLI(t, dir, "", "--adapter", "fake", "system", "pve1")
	if code != 0 || errs != "" || !strings.Contains(out, "90 seconden") || !strings.Contains(out, "8192 MB") {
		t.Fatalf("code %d %q %q", code, out, errs)
	}
	_, m, _ := systemJSON(t, dir, "--adapter", "fake", "system", "pve1", "--json")
	if m["clock_skew_seconds"] != 90.0 || m["memory_mb"] != 8192.0 {
		t.Errorf("%v", m)
	}
}

func TestSystemDNSFailOnlyAffectsDNS(t *testing.T) {
	dir := preflightSetup(t)
	t.Setenv("APP_FAKE_DNS_FAIL", "1")
	code, out, errs := secretCLI(t, dir, "", "--adapter", "fake", "system", "pve1")
	if code != 0 || errs != "" || strings.Count(out, "fout:") != 1 || !strings.Contains(out, "4 kernen") {
		t.Fatalf("code %d %q %q", code, out, errs)
	}
	code, m, _ := systemJSON(t, dir, "--adapter", "fake", "system", "pve1", "--json")
	if code != 0 || m["dns_ok"] != false || m["dns_error"] == "" || m["internet_ok"] != true || m["memory_mb"] != 8192.0 {
		t.Fatalf("code %d %v", code, m)
	}
	for _, k := range []string{"cpu_error", "memory_error", "disk_error", "network_error", "clock_error", "internet_error"} {
		if m[k] != "" {
			t.Errorf("%s = %v", k, m[k])
		}
	}
}

func TestSystemRealIsNotImplementedExit1(t *testing.T) {
	dir := preflightSetup(t)
	code, out, errs := secretCLI(t, dir, "", "--adapter", "real", "system", "pve1")
	if code != 1 || out != "" || !strings.Contains(errs, "niet geïmplementeerd") || strings.Contains(errs, "goroutine") ||
		strings.Contains(errs, "panic") || strings.Contains(errs, hostTestSecret) {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errs)
	}
}

func TestSystemUsageAndUnknownHost(t *testing.T) {
	secretKeyEnv(t)
	dir := t.TempDir()
	for _, args := range [][]string{{"system"}, {"system", "--bogus"}, {"system", "a", "b"}} {
		code, _, errs := secretCLI(t, dir, "", append([]string{"--adapter", "fake"}, args...)...)
		if code != 2 || errs == "" {
			t.Errorf("%v: code %d, stderr %q", args, code, errs)
		}
	}
	code, out, errs := secretCLI(t, dir, "", "--adapter", "fake", "system", "onbekend")
	if code != 1 || out != "" || !strings.Contains(errs, "onbekend") {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errs)
	}
}

func TestHelpListsSystemAndSystemHelpShowsUsage(t *testing.T) {
	dir := t.TempDir()
	code, out, _ := secretCLI(t, dir, "", "help")
	if code != 0 || !strings.Contains(out, "system") {
		t.Errorf("help: code %d:\n%s", code, out)
	}
	code, out, _ = secretCLI(t, dir, "", "system", "--help")
	if code != 0 || !strings.Contains(out, "app system NAAM") {
		t.Errorf("system --help: code %d:\n%s", code, out)
	}
}
