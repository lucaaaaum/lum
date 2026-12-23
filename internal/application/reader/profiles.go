package reader

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/google/uuid"

	"lum/ent"
	"lum/ent/readerprofile"
	appdocuments "lum/internal/application/documents"
	"lum/internal/domain/documents"
	"lum/internal/domain/reader"
)

// Setting names a setting a profile may set, and restore to its default.
type Setting string

const (
	SettingFlow               Setting = "flow"
	SettingWheelPaging        Setting = "wheel_paging"
	SettingColumnCount        Setting = "column_count"
	SettingFontSize           Setting = "font_size"
	SettingLineHeight         Setting = "line_height"
	SettingFetchAhead         Setting = "fetch_ahead"
	SettingFetchBehind        Setting = "fetch_behind"
	SettingNotePopups         Setting = "note_popups"
	SettingLinkPopups         Setting = "link_popups"
	SettingExternalLinkPopups Setting = "external_link_popups"
)

func (Setting) Values() []string {
	return []string{
		string(SettingFlow), string(SettingWheelPaging), string(SettingColumnCount), string(SettingFontSize), string(SettingLineHeight),
		string(SettingFetchAhead), string(SettingFetchBehind),
		string(SettingNotePopups), string(SettingLinkPopups), string(SettingExternalLinkPopups),
	}
}

// ProfileChanges holds what a user sets on a profile; nil fields stay as they
// are, and Restore lists the settings the profile forgets, so they take their
// default again.
type ProfileChanges struct {
	Name               *string
	Flow               *reader.Flow
	WheelPaging        *reader.WheelPaging
	ColumnCount        *int
	FontSize           *int
	LineHeight         *float64
	FetchAhead         *int
	FetchBehind        *int
	NotePopups         *bool
	LinkPopups         *bool
	ExternalLinkPopups *bool
	Restore            []Setting
}

// ErrSetAndRestored is returned for a change that both sets a setting and
// restores it, whose meaning is unclear.
var ErrSetAndRestored = errors.New("a setting cannot be both changed and restored")

// Profiles lists a user's profiles by name.
func Profiles(ctx context.Context, client *ent.Client, userId uuid.UUID, page appdocuments.Page) ([]*ent.ReaderProfile, int, error) {
	query := client.ReaderProfile.Query().Where(readerprofile.UserID(userId))
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	profiles, err := query.
		Order(ent.Asc(readerprofile.FieldName), ent.Asc(readerprofile.FieldID)).
		Offset(page.Offset).
		Limit(page.Limit).
		All(ctx)
	return profiles, total, err
}

// Profile finds one of a user's profiles; another user's is not found.
func Profile(ctx context.Context, client *ent.Client, userId, profileId uuid.UUID) (*ent.ReaderProfile, error) {
	return client.ReaderProfile.Query().
		Where(readerprofile.ID(profileId), readerprofile.UserID(userId)).
		Only(ctx)
}

// CreateProfile saves a new profile holding only the settings changes sets.
func CreateProfile(ctx context.Context, client *ent.Client, userId uuid.UUID, changes ProfileChanges, limit documents.ReaderFetch) (*ent.ReaderProfile, error) {
	if err := check(changes, limit); err != nil {
		return nil, err
	}
	return client.ReaderProfile.Create().
		SetUserID(userId).
		SetName(nameOf(changes.Name)).
		SetNillableFlow(changes.Flow).
		SetNillableWheelPaging(changes.WheelPaging).
		SetNillableColumnCount(changes.ColumnCount).
		SetNillableFontSize(changes.FontSize).
		SetNillableLineHeight(changes.LineHeight).
		SetNillableFetchAhead(changes.FetchAhead).
		SetNillableFetchBehind(changes.FetchBehind).
		SetNillableNotePopups(changes.NotePopups).
		SetNillableLinkPopups(changes.LinkPopups).
		SetNillableExternalLinkPopups(changes.ExternalLinkPopups).
		Save(ctx)
}

// check refuses, as a whole, changes the reader could not honor: fetching
// more than the instance allows, or setting and restoring one setting.
func check(changes ProfileChanges, limit documents.ReaderFetch) error {
	if !limit.Allows(changes.FetchAhead, changes.FetchBehind) {
		return documents.ErrAboveReaderFetchLimit
	}
	set := map[Setting]bool{
		SettingFlow:               changes.Flow != nil,
		SettingWheelPaging:        changes.WheelPaging != nil,
		SettingColumnCount:        changes.ColumnCount != nil,
		SettingFontSize:           changes.FontSize != nil,
		SettingLineHeight:         changes.LineHeight != nil,
		SettingFetchAhead:         changes.FetchAhead != nil,
		SettingFetchBehind:        changes.FetchBehind != nil,
		SettingNotePopups:         changes.NotePopups != nil,
		SettingLinkPopups:         changes.LinkPopups != nil,
		SettingExternalLinkPopups: changes.ExternalLinkPopups != nil,
	}
	if slices.ContainsFunc(changes.Restore, func(setting Setting) bool { return set[setting] }) {
		return ErrSetAndRestored
	}
	return nil
}

func nameOf(name *string) string {
	if name == nil {
		return ""
	}
	return strings.TrimSpace(*name)
}

// UpdateProfile applies changes to a profile.
func UpdateProfile(ctx context.Context, profile *ent.ReaderProfile, changes ProfileChanges, limit documents.ReaderFetch) (*ent.ReaderProfile, error) {
	if err := check(changes, limit); err != nil {
		return nil, err
	}
	update := profile.Update().
		SetNillableFlow(changes.Flow).
		SetNillableWheelPaging(changes.WheelPaging).
		SetNillableColumnCount(changes.ColumnCount).
		SetNillableFontSize(changes.FontSize).
		SetNillableLineHeight(changes.LineHeight).
		SetNillableFetchAhead(changes.FetchAhead).
		SetNillableFetchBehind(changes.FetchBehind).
		SetNillableNotePopups(changes.NotePopups).
		SetNillableLinkPopups(changes.LinkPopups).
		SetNillableExternalLinkPopups(changes.ExternalLinkPopups)
	if changes.Name != nil {
		update.SetName(nameOf(changes.Name))
	}
	for _, setting := range changes.Restore {
		switch setting {
		case SettingFlow:
			update.ClearFlow()
		case SettingWheelPaging:
			update.ClearWheelPaging()
		case SettingColumnCount:
			update.ClearColumnCount()
		case SettingFontSize:
			update.ClearFontSize()
		case SettingLineHeight:
			update.ClearLineHeight()
		case SettingFetchAhead:
			update.ClearFetchAhead()
		case SettingFetchBehind:
			update.ClearFetchBehind()
		case SettingNotePopups:
			update.ClearNotePopups()
		case SettingLinkPopups:
			update.ClearLinkPopups()
		case SettingExternalLinkPopups:
			update.ClearExternalLinkPopups()
		}
	}
	return update.Save(ctx)
}

// DeleteProfile removes one of a user's profiles. A device that used it asks
// for a profile again the next time a book opens there.
func DeleteProfile(ctx context.Context, client *ent.Client, profile *ent.ReaderProfile) error {
	return client.ReaderProfile.DeleteOne(profile).Exec(ctx)
}
