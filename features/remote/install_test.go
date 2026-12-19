package remote

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"fosyxinstaller/features/pvelocal"
)

// memSys is een pvelocal.Sys in het geheugen.
type memSys struct {
	files    map[string][]byte
	cmds     []string
	out      map[string]string
	failOn   string
	rebooted bool
}

func (m *memSys) ReadFile(p string) ([]byte, error) {
	if v, ok := m.files[p]; ok {
		return v, nil
	}
	return nil, fmt.Errorf("%s: %w", p, os.ErrNotExist)
}
func (m *memSys) WriteFile(p string, d []byte, _ uint32) error { m.files[p] = d; return nil }
func (m *memSys) Remove(p string) error                        { delete(m.files, p); return nil }
func (m *memSys) Download(context.Context, string) ([]byte, error) {
	return nil, errors.New("niet verwacht")
}
func (m *memSys) Reboot(context.Context) error { m.rebooted = true; return nil }
func (m *memSys) Run(_ context.Context, c pvelocal.Cmd) (string, error) {
	key := strings.TrimSpace(c.Name + " " + strings.Join(c.Args, " "))
	m.cmds = append(m.cmds, key)
	if m.failOn != "" && strings.Contains(key, m.failOn) {
		return "", errors.New("E: kapot")
	}
	if v, ok := m.out[key]; ok {
		return v, nil
	}
	switch key {
	case "systemctl is-active networking.service":
		return "active\n", nil
	case "systemctl is-enabled networking.service":
		return "enabled\n", nil
	case "hostname":
		return "pve1\n", nil
	}
	return "", nil
}

func newMem(done ...string) *memSys {
	m := &memSys{files: map[string][]byte{}, out: map[string]string{}}
	st := `{"done":[`
	for i, d := range done {
		if i > 0 {
			st += ","
		}
		st += `"` + d + `"`
	}
	m.files[pvelocal.StatePath] = []byte(st + `]}`)
	return m
}

func params(m *memSys, reconnect func(context.Context) error) InstallParams {
	fc := &fakeClock{now: time.Unix(0, 0)}
	return InstallParams{Sys: m, Reconnect: reconnect, Clock: fc.clock(), FirstWait: 15 * time.Second,
		Timeout: 10 * time.Minute, Interval: 5 * time.Second}
}

func TestInstallResumesAfterRebootWithoutRepeatingSteps(t *testing.T) {
	m := newMem("hosts", "repository", "upgrade", "kernel")
	tries := 0
	p := params(m, func(context.Context) error {
		tries++
		if tries < 3 {
			return errors.New("connection refused")
		}
		return nil
	})
	if err := Install(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	all := strings.Join(m.cmds, "\n")
	if !m.rebooted || tries != 3 {
		t.Fatalf("rebooted=%v tries=%d", m.rebooted, tries)
	}
	if strings.Contains(all, "full-upgrade") || strings.Contains(all, "proxmox-default-kernel") {
		t.Fatalf("voltooide stappen herhaald:\n%s", all)
	}
	if !strings.Contains(all, "proxmox-ve") || !strings.Contains(all, "linux-image-amd64") {
		t.Fatalf("stappen na de herstart ontbreken:\n%s", all)
	}
	if !strings.Contains(string(m.files[pvelocal.StatePath]), "bridge") {
		t.Fatalf("staat: %s", m.files[pvelocal.StatePath])
	}
}

func TestInstallGivesUpWhenSSHNeverReturns(t *testing.T) {
	m := newMem("hosts", "repository", "upgrade", "kernel")
	p := params(m, func(context.Context) error { return errors.New("connection refused") })
	err := Install(context.Background(), p)
	if err == nil || !strings.Contains(err.Error(), "10m0s") {
		t.Fatalf("err=%v", err)
	}
}

func TestInstallReportsFailedStep(t *testing.T) {
	m := newMem("hosts", "repository")
	m.failOn = "update"
	err := Install(context.Background(), params(m, func(context.Context) error { return nil }))
	if err == nil || !strings.Contains(err.Error(), "upgrade") {
		t.Fatalf("err=%v", err)
	}
	if strings.Contains(string(m.files[pvelocal.StatePath]), "upgrade") {
		t.Fatal("mislukte stap mag niet als klaar staan")
	}
}

func TestVerify(t *testing.T) {
	m := newMem()
	m.out["pveversion"] = "pve-manager/9.0.3/abc (running kernel: 6.14)\n"
	m.out["ip -4 -o addr show dev vmbr0"] = "5: vmbr0    inet 10.0.0.2/24 scope global vmbr0\n"
	if err := Verify(context.Background(), m); err != nil {
		t.Fatal(err)
	}
	m.out["ip -4 -o addr show dev vmbr0"] = ""
	if err := Verify(context.Background(), m); err == nil || !strings.Contains(err.Error(), "vmbr0") {
		t.Fatalf("err=%v", err)
	}
	m.out["pveversion"] = "pve-manager/8.4.1/x"
	if err := Verify(context.Background(), m); err == nil || !strings.Contains(err.Error(), "pveversion") {
		t.Fatalf("err=%v", err)
	}
}
