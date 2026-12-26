package documents

import (
	"context"
	"errors"
	"slices"

	"entgo.io/ent/dialect/sql"
	"github.com/google/uuid"

	"lum/ent"
	entreading "lum/ent/reading"
	"lum/ent/readthrough"
	"lum/internal/domain/reading"
)

// stamp writes on a reading's read-throughs the days its change of status
// marks.
func stamp(ctx context.Context, client *ent.Client, readingId uuid.UUID, from, to *reading.Status, today reading.Day) error {
	latest, err := latestReadThrough(ctx, client, readingId)
	if err != nil {
		return err
	}
	underway := latest != nil && latest.FinishedOn == nil
	stamps := reading.StampsOf(from, to, underway)
	switch {
	case stamps.Start:
		return client.ReadThrough.Create().SetReadingID(readingId).SetStartedOn(today).Exec(ctx)
	case stamps.Finish && underway:
		// A device further west may still be on the day before.
		return latest.Update().SetFinishedOn(max(today, valueOf(latest.StartedOn))).Exec(ctx)
	case stamps.Finish:
		return client.ReadThrough.Create().SetReadingID(readingId).SetFinishedOn(today).Exec(ctx)
	}
	return nil
}

func latestReadThrough(ctx context.Context, client *ent.Client, readingId uuid.UUID) (*ent.ReadThrough, error) {
	latest, err := client.ReadThrough.Query().
		Where(readthrough.ReadingID(readingId)).
		Order(readthrough.ByID(sql.OrderDesc())).
		First(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	return latest, err
}

// takeBackStamp removes the day the reading's current status stamped today,
// for a user who chose it, or reached the end of the book, by mistake. An
// older day stays: it is a record by then, which the user corrects by hand.
func takeBackStamp(ctx context.Context, client *ent.Client, readingId uuid.UUID, status *reading.Status, today reading.Day) error {
	latest, err := latestReadThrough(ctx, client, readingId)
	if err != nil || latest == nil || status == nil {
		return err
	}
	switch {
	case *status == reading.StatusRead && valueOf(latest.FinishedOn) == today:
		if latest.StartedOn == nil {
			return client.ReadThrough.DeleteOne(latest).Exec(ctx)
		}
		return latest.Update().ClearFinishedOn().Exec(ctx)
	case *status == reading.StatusReading && latest.FinishedOn == nil && valueOf(latest.StartedOn) == today:
		return client.ReadThrough.DeleteOne(latest).Exec(ctx)
	}
	return nil
}

// ReadThroughs lists the times a user read a Document, the latest first.
func ReadThroughs(ctx context.Context, client *ent.Client, userId, documentId uuid.UUID, page Page) ([]*ent.ReadThrough, int, error) {
	query := readThroughsOf(client, userId, documentId)
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	found, err := query.
		Order(readthrough.ByID(sql.OrderDesc())).
		Offset(page.Offset).
		Limit(page.Limit).
		All(ctx)
	return found, total, err
}

func readThroughsOf(client *ent.Client, userId, documentId uuid.UUID) *ent.ReadThroughQuery {
	return client.ReadThrough.Query().Where(readthrough.HasReadingWith(
		entreading.UserID(userId),
		entreading.DocumentID(documentId),
	))
}

// ReadThrough returns one of the times a user read a Document.
func ReadThrough(ctx context.Context, client *ent.Client, userId, documentId, id uuid.UUID) (*ent.ReadThrough, error) {
	return readThroughsOf(client, userId, documentId).Where(readthrough.ID(id)).Only(ctx)
}

// ReadThroughField names a day a user may clear.
type ReadThroughField string

const (
	ReadThroughFieldStartedOn  ReadThroughField = "started_on"
	ReadThroughFieldFinishedOn ReadThroughField = "finished_on"
)

func (ReadThroughField) Values() []string {
	return []string{string(ReadThroughFieldStartedOn), string(ReadThroughFieldFinishedOn)}
}

// ReadThroughChanges holds the days a user corrects; nil ones stay as they
// are, and Clear lists those left without a value.
type ReadThroughChanges struct {
	StartedOn  *reading.Day
	FinishedOn *reading.Day
	Clear      []ReadThroughField
}

var (
	ErrFinishedBeforeStarted = errors.New("a book cannot be finished before it was started")
	// ErrNoDay is returned for a change that would leave a read-through
	// saying nothing; it is deleted instead.
	ErrNoDay = errors.New("a read-through keeps at least one of its days")
)

// UpdateReadThrough corrects the days of a read-through.
func UpdateReadThrough(ctx context.Context, found *ent.ReadThrough, changes ReadThroughChanges) (*ent.ReadThrough, error) {
	clearsStart := slices.Contains(changes.Clear, ReadThroughFieldStartedOn)
	clearsFinish := slices.Contains(changes.Clear, ReadThroughFieldFinishedOn)
	if clearsStart && changes.StartedOn != nil || clearsFinish && changes.FinishedOn != nil {
		return nil, ErrSetAndCleared
	}
	startedOn := corrected(found.StartedOn, changes.StartedOn, clearsStart)
	finishedOn := corrected(found.FinishedOn, changes.FinishedOn, clearsFinish)
	if startedOn == nil && finishedOn == nil {
		return nil, ErrNoDay
	}
	if startedOn != nil && finishedOn != nil && *finishedOn < *startedOn {
		return nil, ErrFinishedBeforeStarted
	}
	update := found.Update().SetNillableStartedOn(startedOn).SetNillableFinishedOn(finishedOn)
	if clearsStart {
		update.ClearStartedOn()
	}
	if clearsFinish {
		update.ClearFinishedOn()
	}
	return update.Save(ctx)
}

func corrected(saved, chosen *reading.Day, clears bool) *reading.Day {
	switch {
	case clears:
		return nil
	case chosen != nil:
		return chosen
	}
	return saved
}
