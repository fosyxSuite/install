package adapters

import (
	"context"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"
)

type execPM struct {
	ProxmoxClient
	cmds     [][]string
	failWord string // elk commando met dit woord geeft exitcode 1
	notReady int    // zoveel keer faalt het ready-commando
}

func (e *execPM) ExecInLXC(_ context.Context, _ int, cmd []string) (ExecResult, error) {
	e.cmds = append(e.cmds, cmd)
	line := strings.Join(cmd, " ")
	if e.failWord != "" && strings.Contains(line, e.failWord) {
		return ExecResult{ExitCode: 1, Stderr: "boem"}, nil
	}
	if line == strings.Join(readyCommand(), " ") && e.notReady > 0 {
		e.notReady--
		return ExecResult{ExitCode: 1}, nil
	}
	return ExecResult{}, nil
}

func (e *execPM) all() string {
	var b strings.Builder
	for _, c := range e.cmds {
		b.WriteString(strings.Join(c, " ") + "\n")
	}
	return b.String()
}

func TestBuildDBDSNMatchesDefinition(t *testing.T) {
	u, err := url.Parse(BuildDBDSN("fosyx-core", "p@ss/w:rd"))
	if err != nil {
		t.Fatal(err)
	}
	pw, _ := u.User.Password()
	if u.Scheme != "postgres" || u.User.Username() != DBUser || pw != "p@ss/w:rd" ||
		u.Hostname() != "fosyx-core" || u.Port() != strconv.Itoa(DBPort) || u.Path != "/"+DBName {
		t.Fatalf("dsn klopt niet met de definitie: %s", u.Redacted())
	}
}

func TestInstallYugabyteUsesDefinitionAndNeverShowsPassword(t *testing.T) {
	pm := &execPM{}
	d := NewRealDBM(pm, 105, nil)
	if err := d.InstallYugabyte(context.Background(), DBMSpec{Container: "c", Password: "Zeer-Geheim-1"}); err != nil {
		t.Fatal(err)
	}
	all := pm.all()
	for _, want := range []string{DBUser, DBName, "yugabyte", "curl"} {
		if !strings.Contains(all, want) {
			t.Errorf("opdrachten missen %q:\n%s", want, all)
		}
	}
	if strings.Contains(all, "Zeer-Geheim-1") {
		t.Fatal("wachtwoord staat leesbaar in een commando")
	}
}

func TestInstallYugabyteOfflineUsesNoNetwork(t *testing.T) {
	pm := &execPM{}
	d := NewRealDBM(pm, 105, []byte("archief"))
	if err := d.InstallYugabyte(context.Background(), DBMSpec{Container: "c", Password: "pw-123456"}); err != nil {
		t.Fatal(err)
	}
	all := strings.ToLower(pm.all())
	for _, bad := range []string{"curl", "wget", "http"} {
		if strings.Contains(all, bad) {
			t.Fatalf("offline-installatie gebruikt %q:\n%s", bad, all)
		}
	}
}

func TestInstallYugabyteFailureSaysDatabaseWithoutPassword(t *testing.T) {
	pm := &execPM{failWord: "systemctl"}
	d := NewRealDBM(pm, 105, nil)
	err := d.InstallYugabyte(context.Background(), DBMSpec{Container: "c", Password: "Zeer-Geheim-1"})
	if err == nil || !strings.Contains(err.Error(), "database") || strings.Contains(err.Error(), "Zeer-Geheim-1") {
		t.Fatalf("fout = %v", err)
	}
}

func TestYugabyteCommandsOfflineHasNoDownload(t *testing.T) {
	var online, offline strings.Builder
	for _, c := range yugabyteCommands(true) {
		online.WriteString(strings.Join(c, " "))
	}
	for _, c := range yugabyteCommands(false) {
		offline.WriteString(strings.Join(c, " "))
	}
	if !strings.Contains(online.String(), "curl") || strings.Contains(offline.String(), "curl") {
		t.Fatal("curl hoort alleen bij online installeren")
	}
}

func TestWaitReadyPollsUntilReadyAndTimesOut(t *testing.T) {
	pm := &execPM{notReady: 2}
	d := &RealDBM{PM: pm, VMID: 105, Sleep: func(context.Context) {}}
	if err := d.WaitReady(context.Background(), time.Second); err != nil {
		t.Fatalf("moest klaar zijn: %v", err)
	}
	never := &RealDBM{PM: &execPM{notReady: 1 << 30}, VMID: 105, Sleep: func(context.Context) { time.Sleep(time.Millisecond) }}
	err := never.WaitReady(context.Background(), 30*time.Millisecond)
	if err == nil || !strings.Contains(err.Error(), "time-out") || !strings.Contains(err.Error(), "database") {
		t.Fatalf("fout = %v", err)
	}
}
