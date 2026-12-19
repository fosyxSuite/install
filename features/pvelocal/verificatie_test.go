package pvelocal

import (
	"context"
	"os"
	"strings"
	"testing"
)

func TestVerificatieDocumentListsCriteriaAndReadmeLinks(t *testing.T) {
	raw, err := os.ReadFile("VERIFICATIE.md")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(raw), "\n")
	count := 0
	for i, l := range lines {
		if !strings.HasPrefix(l, "Verificatie:") {
			continue
		}
		count++
		if i+1 >= len(lines) || !strings.HasPrefix(lines[i+1], "Verwacht:") {
			t.Fatalf("regel %d mist een Verwacht-regel: %q", i+1, l)
		}
	}
	if count < 6 {
		t.Fatalf("minstens 6 Verificatie-regels, kreeg %d", count)
	}
	doc := string(raw)
	for _, want := range []string{
		"Verificatie: `pveversion`",
		"pve-manager/9",
		"Verificatie: `systemctl list-unit-files 'fosyx-installer-resume*'`",
		"0 unit files",
		"kale Debian 13-host",
	} {
		if !strings.Contains(doc, want) {
			t.Fatalf("VERIFICATIE.md mist %q", want)
		}
	}
	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(readme), "VERIFICATIE.md") {
		t.Fatal("README.md verwijst niet naar VERIFICATIE.md")
	}
}

func hasResumeUnit(f *fakeSys) bool {
	for p := range f.files {
		if strings.Contains(p, "fosyx-installer-resume") {
			return true
		}
	}
	return false
}

func TestResumeUnitIsCreatedThenRemovedAfterFullRun(t *testing.T) {
	if !strings.HasPrefix(UnitName, "fosyx-installer-resume") {
		t.Fatalf("unitnaam: %s", UnitName)
	}
	f := goodFake(t)
	preDone(f, StepHosts, StepRepository, StepUpgrade)
	ctx := context.Background()
	out, err := Run(ctx, f, Options{Exe: "/root/fosyx-installer"})
	if err != nil || !out.Rebooting {
		t.Fatalf("out=%+v err=%v", out, err)
	}
	if !hasResumeUnit(f) {
		t.Fatal("resume-unit moet na de herstart-stap bestaan")
	}
	out, err = Run(ctx, f, Options{Exe: "/root/fosyx-installer"})
	if err != nil || !out.Done {
		t.Fatalf("out=%+v err=%v", out, err)
	}
	if hasResumeUnit(f) {
		t.Fatal("geen unit 'fosyx-installer-resume*' mag overblijven na afloop")
	}
}
