package state

import (
	"context"
	"strings"
	"testing"
	"time"

	"fosyxinstaller/platform"
)

func newLogRepo(t *testing.T) (*LogRepository, func() string) {
	t.Helper()
	db, err := platform.OpenDB(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := platform.Migrate(db); err != nil {
		t.Fatal(err)
	}
	fixed := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	repo := NewLogRepository(db, func() time.Time { return fixed })
	dump := func() string {
		rows, err := db.Query(`SELECT installatie_id, tijdstip, niveau, stap, bericht FROM logregels ORDER BY id`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var sb strings.Builder
		for rows.Next() {
			var id int64
			var a, b, c, d string
			if err := rows.Scan(&id, &a, &b, &c, &d); err != nil {
				t.Fatal(err)
			}
			sb.WriteString(a + "|" + b + "|" + c + "|" + d + "\n")
		}
		return sb.String()
	}
	return repo, dump
}

func TestAppendStoresMaskedLineInTable(t *testing.T) {
	repo, dump := newLogRepo(t)
	ctx := context.Background()
	line := LogLine{InstallID: 1, Level: LogError, Step: "database", Message: "mislukt: token=SUPERGEHEIM en wachtwoord hunter2"}
	if err := repo.Append(ctx, line, []string{"hunter2"}); err != nil {
		t.Fatal(err)
	}
	raw := dump()
	for _, geheim := range []string{"SUPERGEHEIM", "hunter2"} {
		if strings.Contains(raw, geheim) {
			t.Fatalf("%s staat in logregels: %q", geheim, raw)
		}
	}
	if !strings.Contains(raw, "database") || !strings.Contains(raw, "mislukt") {
		t.Fatalf("regel mist stap of tekst: %q", raw)
	}
}

func TestListReturnsOnlyOwnInstallInOrder(t *testing.T) {
	repo, _ := newLogRepo(t)
	ctx := context.Background()
	for _, l := range []LogLine{
		{InstallID: 1, Step: "a", Message: "start"},
		{InstallID: 2, Step: "x", Message: "andere"},
		{InstallID: 1, Level: LogError, Step: "a", Message: "mislukt"},
	} {
		if err := repo.Append(ctx, l, nil); err != nil {
			t.Fatal(err)
		}
	}
	got, err := repo.List(ctx, 1)
	if err != nil || len(got) != 2 {
		t.Fatalf("got %v, err %v", got, err)
	}
	if got[0].Message != "start" || got[0].Level != LogInfo || got[1].Level != LogError {
		t.Fatalf("volgorde of niveau fout: %+v", got)
	}
	if !got[0].At.Equal(time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)) {
		t.Fatalf("tijdstip %v", got[0].At)
	}
	if none, err := repo.List(ctx, 99); err != nil || len(none) != 0 {
		t.Fatalf("leeg verwacht: %v %v", none, err)
	}
}
