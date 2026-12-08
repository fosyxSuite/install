package adapters

import (
	"context"
	"strings"
	"testing"
)

func TestFakeCoreDefaultSucceeds(t *testing.T) {
	for _, sc := range []string{"", "ok", CoreScenarioFor("iets-anders")} {
		c, err := NewFakeCore(sc)
		if err != nil {
			t.Fatal(err)
		}
		ctx := context.Background()
		if err := c.StartCore(ctx, CoreSpec{Container: "core"}); err != nil {
			t.Fatal(err)
		}
		if err := c.CreateAdmin(ctx, "admin", "geheim-123"); err != nil {
			t.Fatal(err)
		}
		if err := c.Health(ctx); err != nil {
			t.Fatal(err)
		}
	}
}

func TestFakeCoreHealthFailsReadably(t *testing.T) {
	c, _ := NewFakeCore(CoreScenarioFor("health-faalt"))
	err := c.Health(context.Background())
	if err == nil || !strings.Contains(err.Error(), "gezondheidscontrole") {
		t.Fatalf("fout = %v", err)
	}
	if c.StartCore(context.Background(), CoreSpec{Container: "core"}) != nil {
		t.Fatal("start moet slagen")
	}
}

func TestFakeCoreFailuresNeverShowPassword(t *testing.T) {
	c, _ := NewFakeCore("admin-faalt")
	err := c.CreateAdmin(context.Background(), "admin", "geheim-123")
	if err == nil || strings.Contains(err.Error(), "geheim-123") {
		t.Fatalf("fout = %v", err)
	}
	s, _ := NewFakeCore("start-faalt")
	err = s.StartCore(context.Background(), CoreSpec{Container: "core"})
	if err == nil || !strings.Contains(err.Error(), "core") {
		t.Fatalf("fout = %v", err)
	}
}

func TestNewFakeCoreUnknownScenario(t *testing.T) {
	if _, err := NewFakeCore("rommel"); err == nil {
		t.Fatal("onbekend scenario moet falen")
	}
}
