package adapters

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestCoreTokenPrivilegesExact(t *testing.T) {
	want := []string{"VM.Allocate", "VM.Audit", "VM.PowerMgmt",
		"VM.Config.CDROM", "VM.Config.CPU", "VM.Config.Cloudinit", "VM.Config.Disk",
		"VM.Config.HWType", "VM.Config.Memory", "VM.Config.Network", "VM.Config.Options",
		"Datastore.Audit", "Datastore.AllocateSpace", "Sys.Audit"}
	if !reflect.DeepEqual(CoreTokenPrivileges, want) {
		t.Fatalf("rechten: %v", CoreTokenPrivileges)
	}
}

func hostTokenRun(roleAddFails bool, got *[][]string) func(context.Context, []string) (ExecResult, error) {
	return func(ctx context.Context, argv []string) (ExecResult, error) {
		*got = append(*got, argv)
		if roleAddFails && argv[1] == "role" && argv[2] == "add" {
			return ExecResult{ExitCode: 1, Stderr: "role already exists"}, nil
		}
		if argv[1] == "user" && argv[3] == "add" {
			return ExecResult{Stdout: `{"value":"s3cret-value"}`}, nil
		}
		return ExecResult{}, nil
	}
}

func TestHostTokenCreateArgvAddAndModify(t *testing.T) {
	for _, modify := range []bool{false, true} {
		var got [][]string
		tk := &RealHostTokens{Run: hostTokenRun(modify, &got)}
		id, secret, err := tk.CreateToken(context.Background())
		if err != nil || id != CoreTokenID || secret != "s3cret-value" {
			t.Fatalf("%v %q %q", err, id, secret)
		}
		var want [][]string
		if modify {
			want = append(want, pveumRoleArgv("add"))
			want = append(want, pveumRoleArgv("modify"))
		} else {
			want = append(want, pveumRoleArgv("add"))
		}
		want = append(want, []string{"pveum", "user", "token", "add", "root@pam", "fosyx-core", "--privsep", "1", "--output-format", "json"},
			[]string{"pveum", "acl", "modify", "/", "--tokens", "root@pam!fosyx-core", "--roles", "FosyxCore"})
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("argv: %v", got)
		}
		if got[0][4] != "--privs" || got[0][3] != "FosyxCore" {
			t.Fatalf("role argv: %v", got[0])
		}
		for _, a := range got {
			if strings.Contains(strings.Join(a, " "), "s3cret-value") {
				t.Fatal("geheim in argument")
			}
		}
	}
}

func TestRegistryFakeMatchesRealArgvAndMasksSecret(t *testing.T) {
	var real [][]string
	_, _, _ = (&RealHostTokens{Run: hostTokenRun(false, &real)}).CreateToken(context.Background())

	path := filepath.Join(t.TempDir(), "fake-core-hosts.json")
	f, err := NewFakeRegistry("", path)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	id, secret, err := f.CreateToken(ctx)
	if err != nil {
		t.Fatal(err)
	}
	in := CoreHostInput{Name: "pve1", Address: "10.0.0.5", Port: 8006, TokenID: id, TokenSecret: secret}
	if err := f.AddHost(ctx, in); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(f.Commands(), real) {
		t.Fatalf("fake %v != echt %v", f.Commands(), real)
	}
	p := f.Posts()
	if len(p) != 1 || p[0].Name != "pve1" || p[0].Address != "10.0.0.5" || p[0].Port != 8006 ||
		p[0].TokenID != "root@pam!fosyx-core" || p[0].TokenSecret != "***" {
		t.Fatalf("posts: %+v", p)
	}
	data, _ := os.ReadFile(path)
	if strings.Contains(string(data), "fake-token-secret") {
		t.Fatal("geheim in statusbestand")
	}
	var st struct {
		Pveum [][]string `json:"pveum"`
		Posts []HostPost `json:"posts"`
	}
	if err := json.Unmarshal(data, &st); err != nil || !reflect.DeepEqual(st.Pveum, real) || len(st.Posts) != 1 {
		t.Fatalf("bestand: %v %s", err, data)
	}
}

func TestRegistryFakeSecondCreateUsesRoleModify(t *testing.T) {
	f, _ := NewFakeRegistry("", "")
	_, _, _ = f.CreateToken(context.Background())
	_, _, _ = f.CreateToken(context.Background())
	if f.Commands()[3][2] != "modify" {
		t.Fatalf("%v", f.Commands())
	}
}

func TestRegistryRealAddHostPostsAndHidesSecretOnError(t *testing.T) {
	for _, status := range []int{200, 500} {
		var posts []map[string]any
		var auth string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/api/v1/auth/login" {
				_, _ = w.Write([]byte(`{"token":"jwt-1"}`))
				return
			}
			auth = r.Header.Get("Authorization")
			var m map[string]any
			_ = json.NewDecoder(r.Body).Decode(&m)
			posts = append(posts, m)
			if status == 500 {
				w.WriteHeader(500)
				_, _ = w.Write([]byte(`{"message":"boom TOPSECRET"}`))
			}
		}))
		c := NewRealCoreHosts(srv.URL, "admin", "pw")
		err := c.AddHost(context.Background(), CoreHostInput{Name: "n", Address: "10.0.0.5", Port: 8006,
			TokenID: CoreTokenID, TokenSecret: "TOPSECRET"})
		srv.Close()
		if len(posts) != 1 || auth != "Bearer jwt-1" || posts[0]["name"] != "n" ||
			posts[0]["address"] != "10.0.0.5" || posts[0]["token_id"] != CoreTokenID || posts[0]["port"] != float64(8006) {
			t.Fatalf("post: %v %q", posts, auth)
		}
		if status == 200 && err != nil {
			t.Fatal(err)
		}
		if status == 500 && (err == nil || strings.Contains(err.Error(), "TOPSECRET")) {
			t.Fatalf("fout: %v", err)
		}
	}
}
