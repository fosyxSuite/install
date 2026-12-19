package adapters

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestRegistryStateFileEqualsCommandsAndPosts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fake-core-hosts.json")
	ctx := context.Background()
	f, err := NewFakeRegistry("", path)
	if err != nil {
		t.Fatal(err)
	}
	id, secret, err := f.CreateToken(ctx)
	if err != nil {
		t.Fatal(err)
	}
	in := CoreHostInput{Name: "pve1", Address: "10.0.0.5", Port: CoreHostPort, TokenID: id, TokenSecret: secret}
	if err := f.AddHost(ctx, in); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("bestand ontbreekt: %v", err)
	}
	st, raw := readStateFile(t, path)
	if !reflect.DeepEqual(st.Pveum, f.Commands()) {
		t.Fatalf("pveum %v != Commands %v", st.Pveum, f.Commands())
	}
	if !reflect.DeepEqual(st.Posts, f.Posts()) {
		t.Fatalf("posts %v != Posts %v", st.Posts, f.Posts())
	}
	if len(st.Pveum) == 0 || !reflect.DeepEqual(st.Pveum[0], pveumRoleArgv("add")) {
		t.Fatalf("eerste commando: %v", st.Pveum)
	}
	if got := strings.Join(CoreTokenPrivileges, ","); !strings.Contains(strings.Join(st.Pveum[0], " "), "FosyxCore --privs "+got) {
		t.Fatalf("rechten ontbreken of verkeerde volgorde: %v", st.Pveum[0])
	}
	cmds, _ := json.Marshal(f.Commands())
	posts, _ := json.Marshal(f.Posts())
	for _, s := range []string{raw, string(cmds), string(posts)} {
		if strings.Contains(s, "fake-token-secret-") || strings.Contains(s, secret) {
			t.Fatal("geheim gevonden")
		}
	}
}

func TestRegistryNewInstanceSameRecordingsAndMissingPathIsEmpty(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fake-core-hosts.json")
	ctx := context.Background()
	f, _ := NewFakeRegistry("", path)
	id, secret, _ := f.CreateToken(ctx)
	_ = f.AddHost(ctx, CoreHostInput{Name: "n", Address: "10.0.0.5", Port: 8006, TokenID: id, TokenSecret: secret})
	g, err := NewFakeRegistry("", path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(g.Commands(), f.Commands()) || !reflect.DeepEqual(g.Posts(), f.Posts()) {
		t.Fatalf("herladen verschilt: %v %v", g.Commands(), g.Posts())
	}
	h, err := NewFakeRegistry("", filepath.Join(t.TempDir(), "nope", "x.json"))
	if err != nil {
		t.Fatalf("fout bij ontbrekend pad: %v", err)
	}
	if len(h.Commands()) != 0 || len(h.Posts()) != 0 {
		t.Fatal("verwacht lege vastlegging")
	}
}
