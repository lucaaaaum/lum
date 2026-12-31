package documents

import (
	"context"
	"errors"
	"testing"
	"time"

	"lum/internal/domain/auth"
	"lum/internal/domain/reading"
)

func TestPageTimesSumTheVisitsOfEachPage(t *testing.T) {
	client := openClient(t)
	ctx := context.Background()
	machado := userNamed(t, client, "machado", auth.RoleMember)
	d := documentOn(t, client, nil, machado)
	monday := time.Date(1899, 12, 4, 9, 0, 0, 0, time.FixedZone("BRT", -3*60*60))
	visits := []PageVisit{
		{Page: 3, StartedAt: monday, Seconds: 40},
		{Page: 1, StartedAt: monday, Seconds: reading.MaxPageSeconds * 3},
		{Page: 3, StartedAt: monday.Add(time.Hour), Seconds: 20},
		{Page: 2, StartedAt: monday, Seconds: reading.MinPageSeconds - 1},
	}
	if err := RecordPageVisits(ctx, client, machado.ID, d.ID, visits); err != nil {
		t.Fatal(err)
	}
	got, err := PageTimes(ctx, client, machado.ID, d.ID, PageRange{First: 0, Count: 10})
	if err != nil {
		t.Fatal(err)
	}
	want := []PageTime{
		{Page: 1, Seconds: reading.MaxPageSeconds, LastReadAt: monday.UTC()},
		{Page: 3, Seconds: 60, LastReadAt: monday.Add(time.Hour).UTC()},
	}
	if len(got) != len(want) {
		t.Fatalf("PageTimes = %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i].Page != want[i].Page || got[i].Seconds != want[i].Seconds || !got[i].LastReadAt.Equal(want[i].LastReadAt) {
			t.Errorf("page time %d = %+v, want %+v", i, got[i], want[i])
		}
	}

	later, err := PageTimes(ctx, client, machado.ID, d.ID, PageRange{First: 2, Count: 1})
	if err != nil || len(later) != 0 {
		t.Errorf("PageTimes of page 2 alone = %+v, %v, want nothing", later, err)
	}
}

func TestAVisitPastTheBooksLastPageIsRefused(t *testing.T) {
	client := openClient(t)
	ctx := context.Background()
	machado := userNamed(t, client, "machado", auth.RoleMember)
	d := documentOn(t, client, nil, machado)
	client.File.UpdateOneID(d.FileID).SetPages(4).ExecX(ctx)

	err := RecordPageVisits(ctx, client, machado.ID, d.ID, []PageVisit{{Page: 4, StartedAt: time.Now(), Seconds: 30}})
	if !errors.Is(err, ErrPageOutsideBook) {
		t.Errorf("RecordPageVisits past the last page = %v, want ErrPageOutsideBook", err)
	}
	if client.Reading.Query().CountX(ctx) != 0 {
		t.Error("a refused visit saved a reading")
	}
}

func TestVisitsTooShortSaveNoReading(t *testing.T) {
	client := openClient(t)
	ctx := context.Background()
	machado := userNamed(t, client, "machado", auth.RoleMember)
	d := documentOn(t, client, nil, machado)
	if err := RecordPageVisits(ctx, client, machado.ID, d.ID, []PageVisit{{Page: 0, StartedAt: time.Now(), Seconds: 1}}); err != nil {
		t.Fatal(err)
	}
	if client.Reading.Query().CountX(ctx) != 0 {
		t.Error("a visit that does not count saved a reading")
	}
}

func TestParseStoredTime(t *testing.T) {
	want := time.Date(1899, 12, 4, 12, 0, 0, 500, time.UTC)
	for _, stored := range []string{"1899-12-04 12:00:00.0000005 +0000 UTC", "1899-12-04T12:00:00.0000005Z"} {
		got, err := parseStoredTime(stored)
		if err != nil || !got.Equal(want) {
			t.Errorf("parseStoredTime(%q) = %v, %v, want %v", stored, got, err, want)
		}
	}
	if _, err := parseStoredTime("monday"); err == nil {
		t.Error("parseStoredTime read a time out of nothing")
	}
}
