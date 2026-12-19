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

type stateFile struct {
	Pveum [][]string `json:"pveum"`
	Posts []HostPost `json:"posts"`
}

func readStateFile(t *testing.T, path string) (stateFile, string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("statusbestand ontbreekt: %v", err)
	}
	var st stateFile
	if err := json.Unmarshal(data, &st); err != nil {
		t.Fatalf("statusbestand ongeldig: %v", err)
	}
	return st, string(data)
}

func TestRegistryStateFileSurvivesReloadWithArgvAndPosts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fake-core-hosts.json")
	ctx := context.Background()
	f, _ := NewFakeRegistry("", path)
	id, secret, err := f.CreateToken(ctx)
	if err != nil {
		t.Fatal(err)
	}
	in := CoreHostInput{Name: "pve1", Address: "10.0.0.5", Port: CoreHostPort, TokenID: id, TokenSecret: secret}
	if err := f.AddHost(ctx, in); err != nil {
		t.Fatal(err)
	}
	st, raw := readStateFile(t, path)
	want := [][]string{pveumRoleArgv("add"), pveumTokenAddArgv(), pveumACLArgv()}
	if !reflect.DeepEqual(st.Pveum, want) {
		t.Fatalf("pveum in bestand: %v", st.Pveum)
	}
	if len(st.Posts) != 1 || st.Posts[0].TokenSecret != "***" || st.Posts[0].Port != 8006 ||
		st.Posts[0].TokenID != "root@pam!fosyx-core" {
		t.Fatalf("posts in bestand: %+v", st.Posts)
	}
	if strings.Contains(raw, "fake-token-secret-") {
		t.Fatal("geheim in bestand")
	}
	g, _ := NewFakeRegistry("", path)
	if !reflect.DeepEqual(g.Commands(), want) || len(g.Posts()) != 1 {
		t.Fatalf("herladen: %v %v", g.Commands(), g.Posts())
	}
}

func TestRegistryStateFileSecondRunAppendsAndUsesModify(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fake-core-hosts.json")
	ctx := context.Background()
	f, _ := NewFakeRegistry("", path)
	_, _, _ = f.CreateToken(ctx)
	g, _ := NewFakeRegistry("", path)
	if ok, _ := g.TokenExists(ctx); !ok {
		t.Fatal("token moet bestaan na eerste run")
	}
	_ = g.DeleteToken(ctx)
	_, _, _ = g.CreateToken(ctx)
	st, raw := readStateFile(t, path)
	if len(st.Pveum) != 3+1+1+3 {
		t.Fatalf("aantal commando's: %v", st.Pveum)
	}
	if !reflect.DeepEqual(st.Pveum[3], pveumTokenListArgv()) ||
		!reflect.DeepEqual(st.Pveum[4], pveumTokenRemoveArgv()) ||
		!reflect.DeepEqual(st.Pveum[5], pveumRoleArgv("modify")) {
		t.Fatalf("volgorde: %v", st.Pveum)
	}
	if strings.Contains(raw, "fake-token-secret-") {
		t.Fatal("geheim in bestand")
	}
}

func TestRegistryStateFileInFailureScenarios(t *testing.T) {
	ctx := context.Background()
	for _, sc := range []string{RegistryAddFails, RegistryTokenFails} {
		path := filepath.Join(t.TempDir(), "fake-core-hosts.json")
		f, _ := NewFakeRegistry(sc, path)
		id, secret, err := f.CreateToken(ctx)
		if sc == RegistryTokenFails {
			if err == nil {
				t.Fatal("verwacht fout")
			}
			st, _ := readStateFile(t, path)
			if len(st.Pveum) != 1 || !reflect.DeepEqual(st.Pveum[0], pveumRoleArgv("add")) {
				t.Fatalf("%s: %v", sc, st.Pveum)
			}
			continue
		}
		in := CoreHostInput{Name: "n", Address: "10.0.0.5", Port: 8006, TokenID: id, TokenSecret: secret}
		if err := f.AddHost(ctx, in); err == nil {
			t.Fatal("verwacht fout")
		}
		st, raw := readStateFile(t, path)
		if len(st.Posts) != 1 || st.Posts[0].TokenSecret != "***" || strings.Contains(raw, "fake-token-secret-") {
			t.Fatalf("%s: %s", sc, raw)
		}
	}
}
