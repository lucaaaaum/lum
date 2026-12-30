package documents

import (
	"context"
	"errors"
	"slices"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/google/uuid"

	"lum/ent"
	"lum/ent/predicate"
	entreading "lum/ent/reading"
	"lum/ent/user"
	"lum/internal/application/users"
	"lum/internal/domain/auth"
	"lum/internal/domain/reading"
	"lum/internal/domain/sharing"
)

// Reading returns a user's reading of a Document, or, when they never saved
// one, an unsaved Reading with nothing read and the user's default
// visibility.
func Reading(ctx context.Context, client *ent.Client, userId, documentId uuid.UUID) (*ent.Reading, error) {
	found, err := readingQuery(client, userId, documentId).Only(ctx)
	if !ent.IsNotFound(err) {
		return found, err
	}
	settings, err := users.Settings(ctx, client, userId)
	if err != nil {
		return nil, err
	}
	return &ent.Reading{UserID: userId, DocumentID: documentId, Visibility: settings.DefaultReadingVisibility}, nil
}

func readingQuery(client *ent.Client, userId, documentId uuid.UUID) *ent.ReadingQuery {
	return client.Reading.Query().Where(entreading.UserID(userId), entreading.DocumentID(documentId))
}

// Position is where the reader stopped in a Document's publication, after
// Readium's Locator.
type Position struct {
	UnitId string
	// Cfi and Text find the place again on a screen that breaks pages
	// elsewhere; nil when the reader could not tell them.
	Cfi  *string
	Text *string
	// Progression is the fraction of the unit before the place.
	Progression float64
	// TotalProgression is how much of the whole book has been read, through
	// the end of what the reader showed.
	TotalProgression float64
}

// SavePosition saves where a user stopped reading a Document, and moves the
// reading's status on as reading.Progressed says, after the user's settings,
// stamping today on the read-through it starts or finishes.
func SavePosition(ctx context.Context, client *ent.Client, userId, documentId uuid.UUID, position Position, today reading.Day) (*ent.Reading, error) {
	settings, err := users.Settings(ctx, client, userId)
	if err != nil {
		return nil, err
	}
	saved, err := readingQuery(client, userId, documentId).Only(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return nil, err
	}
	var before *reading.Status
	if saved != nil {
		before = saved.Status
	}
	saved, err = savePosition(ctx, client, saved, userId, documentId, position, settings)
	if err != nil {
		return nil, err
	}
	// A book read at one sitting was opened first, so both its days are known.
	opened := reading.Progressed(before, 0, settings.ResumeAbandonedReadings)
	if err := stamp(ctx, client, saved.ID, before, opened, today); err != nil {
		return nil, err
	}
	return saved, stamp(ctx, client, saved.ID, opened, saved.Status, today)
}

func savePosition(ctx context.Context, client *ent.Client, saved *ent.Reading, userId, documentId uuid.UUID, position Position, settings *ent.UserSettings) (*ent.Reading, error) {
	now := time.Now().UTC()
	if saved == nil {
		return client.Reading.Create().
			SetUserID(userId).
			SetDocumentID(documentId).
			SetVisibility(settings.DefaultReadingVisibility).
			SetNillableStatus(reading.Progressed(nil, position.TotalProgression, settings.ResumeAbandonedReadings)).
			SetUnitID(position.UnitId).
			SetNillableCfi(position.Cfi).
			SetNillableText(position.Text).
			SetProgression(position.Progression).
			SetTotalProgression(position.TotalProgression).
			SetLastReadAt(now).
			Save(ctx)
	}
	update := saved.Update().
		SetNillableStatus(reading.Progressed(saved.Status, position.TotalProgression, settings.ResumeAbandonedReadings)).
		SetUnitID(position.UnitId).
		SetProgression(position.Progression).
		SetTotalProgression(position.TotalProgression).
		SetLastReadAt(now)
	if position.Cfi == nil {
		update.ClearCfi()
	} else {
		update.SetCfi(*position.Cfi)
	}
	if position.Text == nil {
		update.ClearText()
	} else {
		update.SetText(*position.Text)
	}
	return update.Save(ctx)
}

// ReadingField names what a user may clear on a reading.
type ReadingField string

const (
	ReadingFieldStatus ReadingField = "status"
	ReadingFieldRating ReadingField = "rating"
)

func (ReadingField) Values() []string {
	return []string{string(ReadingFieldStatus), string(ReadingFieldRating)}
}

// ReadingChanges holds what a user chooses on a reading; nil fields stay as
// they are, and Clear lists those left without a value.
type ReadingChanges struct {
	Status     *reading.Status
	Rating     *int
	Visibility *sharing.Visibility
	Clear      []ReadingField
	// Undo takes back the status the reading has, along with the day it
	// stamped, instead of moving on from it.
	Undo bool
}

// ErrSetAndCleared is returned for a change that both sets a field and clears
// it, whose meaning is unclear.
var ErrSetAndCleared = errors.New("a field cannot be both set and cleared")

// UpdateReading applies a user's choices to their reading of a Document,
// saving it for the first time when they never read it, as when a book is
// marked to be read later. A status it moves on to stamps today, as
// SavePosition does.
func UpdateReading(ctx context.Context, client *ent.Client, userId, documentId uuid.UUID, changes ReadingChanges, today reading.Day) (*ent.Reading, error) {
	clearsStatus := slices.Contains(changes.Clear, ReadingFieldStatus)
	clearsRating := slices.Contains(changes.Clear, ReadingFieldRating)
	if clearsStatus && changes.Status != nil || clearsRating && changes.Rating != nil {
		return nil, ErrSetAndCleared
	}
	saved, err := readingQuery(client, userId, documentId).Only(ctx)
	if ent.IsNotFound(err) {
		settings, err := users.Settings(ctx, client, userId)
		if err != nil {
			return nil, err
		}
		visibility := settings.DefaultReadingVisibility
		if changes.Visibility != nil {
			visibility = *changes.Visibility
		}
		created, err := client.Reading.Create().
			SetUserID(userId).
			SetDocumentID(documentId).
			SetVisibility(visibility).
			SetNillableStatus(changes.Status).
			SetNillableRating(changes.Rating).
			Save(ctx)
		if err != nil {
			return nil, err
		}
		return created, stamp(ctx, client, created.ID, nil, created.Status, today)
	}
	if err != nil {
		return nil, err
	}
	update := saved.Update().
		SetNillableStatus(changes.Status).
		SetNillableRating(changes.Rating).
		SetNillableVisibility(changes.Visibility)
	if clearsStatus {
		update.ClearStatus()
	}
	if clearsRating {
		update.ClearRating()
	}
	if !changes.Undo && startsOver(saved, changes.Status) {
		update.ClearUnitID().ClearCfi().ClearText().ClearProgression().ClearTotalProgression()
	}
	before := saved.Status
	if changes.Undo {
		if err := takeBackStamp(ctx, client, saved.ID, before, today); err != nil {
			return nil, err
		}
		return update.Save(ctx)
	}
	updated, err := update.Save(ctx)
	if err != nil {
		return nil, err
	}
	return updated, stamp(ctx, client, updated.ID, before, updated.Status, today)
}

// startsOver tells whether a user takes up again a book whose place is still
// at its end, where opening it would mark it as read at once.
func startsOver(saved *ent.Reading, status *reading.Status) bool {
	return status != nil && *status == reading.StatusReading &&
		saved.Status != nil && *saved.Status == reading.StatusRead &&
		valueOf(saved.TotalProgression) >= 1
}

// ReadingPolicies are the instance settings that decide whose readings a user
// sees.
type ReadingPolicies struct {
	Readings sharing.ReadingVisibility
	Users    auth.UserVisibility
}

// ReadingsVisibleTo restricts a query to the readings viewer may see: their
// own always, and another user's when the instance lets users choose, that
// user made it public, and the viewer sees both the Document and the account.
// The administrator gets no exception.
func ReadingsVisibleTo(viewer *ent.User, policies ReadingPolicies) predicate.Reading {
	own := entreading.UserID(viewer.ID)
	if policies.Readings == sharing.ReadingVisibilityPrivate {
		return own
	}
	return entreading.Or(
		own,
		entreading.And(
			entreading.VisibilityEQ(sharing.Public),
			entreading.HasDocumentWith(VisibleTo(viewer.ID)),
			entreading.HasUserWith(users.VisibleTo(viewer, policies.Users)),
		),
	)
}

// ReadingsOfOthers lists the readings of a Document other users let viewer
// see, by username.
func ReadingsOfOthers(ctx context.Context, client *ent.Client, viewer *ent.User, documentId uuid.UUID, policies ReadingPolicies, page Page) ([]*ent.Reading, int, error) {
	query := client.Reading.Query().Where(
		entreading.DocumentID(documentId),
		entreading.UserIDNEQ(viewer.ID),
		ReadingsVisibleTo(viewer, policies),
	)
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	readings, err := query.
		WithUser().
		Order(entreading.ByUserField(user.FieldUsername), entreading.ByID(sql.OrderAsc())).
		Offset(page.Offset).
		Limit(page.Limit).
		All(ctx)
	return readings, total, err
}

// WithReadingOf loads, on each Document, the reading of userId alone, which
// FromEntity shows.
func WithReadingOf(query *ent.DocumentQuery, userId uuid.UUID) *ent.DocumentQuery {
	return query.WithReadings(func(q *ent.ReadingQuery) {
		q.Where(entreading.UserID(userId))
	})
}
