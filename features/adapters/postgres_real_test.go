package adapters

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

type pgPM struct {
	ProxmoxClient
	cmds    []string
	out     string
	exit    int
	stderr  string
	execErr error
	failOp  string
}

func (m *pgPM) ExecInLXC(_ context.Context, _ int, cmd []string) (ExecResult, error) {
	m.cmds = append(m.cmds, strings.Join(cmd, " "))
	if m.execErr != nil {
		return ExecResult{}, m.execErr
	}
	return ExecResult{ExitCode: m.exit, Stdout: m.out, Stderr: m.stderr}, nil
}
func (m *pgPM) CreateLXC(context.Context, LXCSpec) error {
	if m.failOp == "create" {
		return errors.New("create mislukt pw-Geheim-9")
	}
	return nil
}
func (m *pgPM) StartLXC(context.Context, int) error { return nil }
func (m *pgPM) StopLXC(context.Context, int) error  { return nil }
func (m *pgPM) DeleteLXC(context.Context, int) error {
	if m.failOp == "delete" {
		return errors.New("delete mislukt")
	}
	return nil
}

func TestRealPostgresAddressFirstIPv4(t *testing.T) {
	pm := &pgPM{out: "2: eth0    inet 10.1.2.3/24 brd 10.1.2.255 scope global eth0\n"}
	p := NewRealPostgres(pm, 105)
	ip, err := p.Address(context.Background(), 106)
	if err != nil || ip != "10.1.2.3" {
		t.Fatalf("ip=%q err=%v", ip, err)
	}
	if pm.cmds[0] != "ip -4 -o addr show dev eth0" {
		t.Fatalf("cmd = %q", pm.cmds[0])
	}
	pm.out = "2: eth0 inet6 fe80::1/64\n"
	if _, err := p.Address(context.Background(), 106); err == nil {
		t.Fatal("geen IPv4 moest fout geven")
	}
}

func TestRealPostgresVMIDIsCorePlusOne(t *testing.T) {
	if NewRealPostgres(&pgPM{}, 105).VMID() != 106 {
		t.Fatal("vmid")
	}
}

func fakeClockPG(pm *pgPM) *RealPostgres {
	now := time.Unix(1000, 0)
	return &RealPostgres{PM: pm, CoreVMID: 105, Interval: 2 * time.Second,
		Now:   func() time.Time { return now },
		Sleep: func(d time.Duration) { now = now.Add(d) }}
}

func TestRealPostgresWaitReady(t *testing.T) {
	pm := &pgPM{}
	if err := fakeClockPG(pm).WaitReady(context.Background(), 106, 10*time.Second); err != nil {
		t.Fatal(err)
	}
	if pm.cmds[0] != "pg_isready -h 127.0.0.1 -p 5432" {
		t.Fatalf("cmd = %q", pm.cmds[0])
	}
	bad := &pgPM{exit: 2}
	err := fakeClockPG(bad).WaitReady(context.Background(), 106, 10*time.Second)
	if err == nil || !strings.Contains(err.Error(), "time-out") {
		t.Fatalf("fout = %v", err)
	}
	if len(bad.cmds) < 2 || len(bad.cmds) > 7 {
		t.Fatalf("pogingen = %d", len(bad.cmds))
	}
}

func TestRealPostgresErrorsNeverShowPassword(t *testing.T) {
	const pw = "pw-Geheim-9"
	ctx := context.Background()

	pm := &pgPM{failOp: "create"}
	err := NewRealPostgres(pm, 105).Create(ctx, PostgresSpec{})
	if err == nil || strings.Contains(err.Error(), pw) {
		t.Fatalf("create: %v", err)
	}

	pm = &pgPM{exit: 1, stderr: "kapot " + pw}
	err = NewRealPostgres(pm, 105).Install(ctx, 106, pw, "10.0.0.0/24")
	if err == nil || strings.Contains(err.Error(), pw) {
		t.Fatalf("install: %v", err)
	}

	pm = &pgPM{execErr: errors.New("ssh " + pw)}
	err = NewRealPostgres(pm, 105).Install(ctx, 106, pw, "10.0.0.0/24")
	if err == nil || strings.Contains(err.Error(), pw) {
		t.Fatalf("install exec: %v", err)
	}

	err = fakeClockPG(&pgPM{exit: 1, stderr: pw}).WaitReady(ctx, 106, 4*time.Second)
	if err == nil || strings.Contains(err.Error(), pw) {
		t.Fatalf("wait: %v", err)
	}
	if _, err := NewRealPostgres(&pgPM{exit: 1, stderr: pw}, 105).Address(ctx, 106); err == nil || strings.Contains(err.Error(), pw) {
		t.Fatalf("address: %v", err)
	}
	if err := NewRealPostgres(&pgPM{failOp: "delete"}, 105).Delete(ctx, 106); err == nil || strings.Contains(err.Error(), pw) {
		t.Fatalf("delete: %v", err)
	}
}
