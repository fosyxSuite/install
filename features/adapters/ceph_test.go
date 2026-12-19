package adapters

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Hersteld: de nephost bewaart een container onder sleutel én als "name" in de spec, dus tekst tellen gaf 2;
// nu wordt het aantal containers met die naam uit de JSON-structuur geteld.
func countCephContainers(t *testing.T, dir string) int {
	t.Helper()
	data, _ := os.ReadFile(filepath.Join(dir, FakeHostFile))
	var doc struct {
		Containers map[string]json.RawMessage `json:"containers"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return 0
	}
	n := 0
	for name := range doc.Containers {
		if name == "h-ceph" {
			n++
		}
	}
	return n
}

func TestFakeCephCreateExistsAccessIdempotentDelete(t *testing.T) {
	ctx, dir := context.Background(), t.TempDir()
	c := NewFakeCeph(dir)
	if err := c.Create(ctx, "h-ceph"); err != nil {
		t.Fatal(err)
	}
	if ok, _ := c.Exists(ctx, "h-ceph"); !ok {
		t.Fatal("Exists false")
	}
	a, err := c.Access(ctx, "h-ceph")
	if err != nil || net.ParseIP(a.Endpoint).To4() == nil || a.Bucket == "" || a.AccessKey == "" || a.SecretKey == "" {
		t.Fatalf("access: %v %v", a, err)
	}
	_ = c.Create(ctx, "h-ceph")
	c2 := NewFakeCeph(dir)
	_ = c2.Create(ctx, "h-ceph")
	a2, _ := c2.Access(ctx, "h-ceph")
	if a2 != a || countCephContainers(t, dir) != 1 {
		t.Fatalf("niet idempotent: %d", countCephContainers(t, dir))
	}
	if err := c2.Delete(ctx, "h-ceph"); err != nil {
		t.Fatal(err)
	}
	if ok, _ := NewFakeCeph(dir).Exists(ctx, "h-ceph"); ok || countCephContainers(t, dir) != 0 {
		t.Fatal("restant na Delete")
	}
}

func TestStorageCoreWritesEnvFile0600(t *testing.T) {
	ctx, dir := context.Background(), t.TempDir()
	ceph := NewFakeCeph(dir)
	_ = ceph.Create(ctx, "h-ceph")
	core, _ := NewFakeCore("")
	sc := &StorageCore{Core: core, Ceph: ceph, CephName: "h-ceph", DataDir: dir}
	if err := sc.StartCore(ctx, CoreSpec{Container: "core"}); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, FakeCoreEnvFile)
	st, err := os.Stat(p)
	if err != nil || st.Mode().Perm() != 0o600 {
		t.Fatalf("rechten: %v %v", st, err)
	}
	data, _ := os.ReadFile(p)
	a, _ := ceph.Access(ctx, "h-ceph")
	for _, w := range []string{"STORAGE_BACKEND=s3", "S3_ENDPOINT=" + a.Endpoint, "S3_BUCKET=h-ceph", "S3_ACCESS_KEY=" + a.AccessKey, "S3_SECRET_KEY=" + a.SecretKey} {
		if !strings.Contains(string(data), w) {
			t.Errorf("mist %q", w)
		}
	}
}

func TestS3AccessAndErrorsNeverShowKeys(t *testing.T) {
	ctx, dir := context.Background(), t.TempDir()
	ceph := NewFakeCeph(dir)
	_ = ceph.Create(ctx, "h-ceph")
	a, _ := ceph.Access(ctx, "h-ceph")
	texts := []string{fmt.Sprintf("%v", a), fmt.Sprintf("%+v", a), fmt.Sprintf("%#v", a), a.String(), fmt.Sprintf("%v", &a)}
	_, e1 := ceph.Access(ctx, "onbekend")
	core, _ := NewFakeCore(CoreStartFails)
	sc := &StorageCore{Core: core, Ceph: ceph, CephName: "h-ceph", DataDir: dir}
	e2 := sc.StartCore(ctx, CoreSpec{Container: "c"})
	sc2 := &StorageCore{Core: core, Ceph: ceph, CephName: "weg", DataDir: dir}
	e3 := sc2.StartCore(ctx, CoreSpec{})
	for _, e := range []error{e1, e2, e3} {
		if e == nil {
			t.Fatal("fout verwacht")
		}
		texts = append(texts, e.Error(), fmt.Sprintf("%v", e))
	}
	for _, s := range texts {
		if strings.Contains(s, a.AccessKey) || strings.Contains(s, a.SecretKey) {
			t.Errorf("sleutel in %q", s)
		}
	}
}

type deadSSH struct{ SSHClient }

func (deadSSH) Run(ctx context.Context, cmd string) (ExecResult, error) {
	return ExecResult{}, errors.New("dial tcp: connection refused")
}

func TestRealCephUnreachableFailsReadably(t *testing.T) {
	ctx := context.Background()
	for _, c := range []*RealCeph{{}, {SSH: deadSSH{}, Host: "192.0.2.1"}} {
		a := DeriveS3Access("h-ceph")
		err := c.Create(ctx, "h-ceph")
		_, err2 := c.Access(ctx, "h-ceph")
		if err == nil || err2 == nil {
			t.Fatal("fout verwacht")
		}
		for _, e := range []string{err.Error(), err2.Error()} {
			if strings.Contains(e, a.AccessKey) || strings.Contains(e, a.SecretKey) || e == "" {
				t.Errorf("onjuiste fout %q", e)
			}
		}
	}
}
