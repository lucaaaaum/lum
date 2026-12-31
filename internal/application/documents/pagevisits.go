package documents

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"time"

	"github.com/google/uuid"

	"lum/ent"
	"lum/ent/document"
	entpagevisit "lum/ent/pagevisit"
	entreading "lum/ent/reading"
	"lum/internal/application/users"
	"lum/internal/domain/reading"
)

// PageVisit is a while a user spent on one page of a Document, from the
// moment it came on the screen.
type PageVisit struct {
	Page      int
	StartedAt time.Time
	Seconds   int
}

// ErrPageOutsideBook is returned for a visit to a page past the book's last.
var ErrPageOutsideBook = errors.New("the book has no such page")

// RecordPageVisits keeps the visits that count as reading, each cut to
// reading.MaxPageSeconds, on the user's reading of a Document, which it saves
// on first use. A visit too short to count is dropped.
func RecordPageVisits(ctx context.Context, client *ent.Client, userId, documentId uuid.UUID, visits []PageVisit) error {
	pages, err := client.Document.Query().Where(document.ID(documentId)).QueryFile().Only(ctx)
	if err != nil {
		return err
	}
	counted := make([]PageVisit, 0, len(visits))
	for _, visit := range visits {
		if pages.Pages != nil && visit.Page >= *pages.Pages {
			return ErrPageOutsideBook
		}
		if seconds, counts := reading.CountedSeconds(visit.Seconds); counts {
			counted = append(counted, PageVisit{Page: visit.Page, StartedAt: visit.StartedAt.UTC(), Seconds: seconds})
		}
	}
	if len(counted) == 0 {
		return nil
	}
	saved, err := readingToWrite(ctx, client, userId, documentId)
	if err != nil {
		return err
	}
	return client.PageVisit.MapCreateBulk(counted, func(create *ent.PageVisitCreate, i int) {
		create.SetReadingID(saved.ID).
			SetPage(counted[i].Page).
			SetStartedAt(counted[i].StartedAt).
			SetSeconds(counted[i].Seconds)
	}).Exec(ctx)
}

// readingToWrite returns a user's reading of a Document, saving one with the
// user's default visibility when they never did.
func readingToWrite(ctx context.Context, client *ent.Client, userId, documentId uuid.UUID) (*ent.Reading, error) {
	found, err := readingQuery(client, userId, documentId).Only(ctx)
	if !ent.IsNotFound(err) {
		return found, err
	}
	settings, err := users.Settings(ctx, client, userId)
	if err != nil {
		return nil, err
	}
	return client.Reading.Create().
		SetUserID(userId).
		SetDocumentID(documentId).
		SetVisibility(settings.DefaultReadingVisibility).
		Save(ctx)
}

// PageTime is all the time a user spent on one page of a Document, and when
// they last read it.
type PageTime struct {
	Page       int
	Seconds    int
	LastReadAt time.Time
}

// PageRange is a run of a book's pages, from First, numbered from 0.
type PageRange struct {
	First int
	Count int
}

// PageTimes sums, page by page, the time a user spent on the pages of a
// Document in a range, leaving out those never read, in page order.
func PageTimes(ctx context.Context, client *ent.Client, userId, documentId uuid.UUID, pages PageRange) ([]PageTime, error) {
	var sums []struct {
		Page    int    `json:"page"`
		Seconds int    `json:"seconds"`
		Last    string `json:"last"`
	}
	err := client.PageVisit.Query().
		Where(
			entpagevisit.HasReadingWith(entreading.UserID(userId), entreading.DocumentID(documentId)),
			entpagevisit.PageGTE(pages.First),
			entpagevisit.PageLT(pages.First+pages.Count),
		).
		GroupBy(entpagevisit.FieldPage).
		Aggregate(
			ent.As(ent.Sum(entpagevisit.FieldSeconds), "seconds"),
			ent.As(ent.Max(entpagevisit.FieldStartedAt), "last"),
		).
		Scan(ctx, &sums)
	if err != nil {
		return nil, err
	}
	times := make([]PageTime, len(sums))
	for i, sum := range sums {
		last, err := parseStoredTime(sum.Last)
		if err != nil {
			return nil, err
		}
		times[i] = PageTime{Page: sum.Page, Seconds: sum.Seconds, LastReadAt: last}
	}
	slices.SortFunc(times, func(a, b PageTime) int { return cmp.Compare(a.Page, b.Page) })
	return times, nil
}

// parseStoredTime reads a time as SQLite hands back an aggregate over a
// datetime column: the text the driver wrote, not a time.Time.
func parseStoredTime(stored string) (time.Time, error) {
	for _, layout := range []string{"2006-01-02 15:04:05.999999999 -0700 MST", time.RFC3339Nano} {
		if parsed, err := time.Parse(layout, stored); err == nil {
			return parsed.UTC(), nil
		}
	}
	return time.Parse(time.RFC3339Nano, stored)
}
