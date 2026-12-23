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
	SettingTypeface           Setting = "typeface"
	SettingLineLength         Setting = "line_length"
	SettingLetterSpacing      Setting = "letter_spacing"
	SettingWordSpacing        Setting = "word_spacing"
	SettingParagraphSpacing   Setting = "paragraph_spacing"
	SettingMarginInline       Setting = "margin_inline"
	SettingMarginBlock        Setting = "margin_block"
	SettingTextAlign          Setting = "text_align"
	SettingHyphenation        Setting = "hyphenation"
	SettingPalette            Setting = "palette"
	SettingTextColor          Setting = "text_color"
	SettingBackgroundColor    Setting = "background_color"
	SettingFetchAhead         Setting = "fetch_ahead"
	SettingFetchBehind        Setting = "fetch_behind"
	SettingNotePopups         Setting = "note_popups"
	SettingLinkPopups         Setting = "link_popups"
	SettingExternalLinkPopups Setting = "external_link_popups"
	SettingAnnouncePages      Setting = "announce_pages"
	SettingHideInterface      Setting = "hide_interface"
)

func (Setting) Values() []string {
	return []string{
		string(SettingFlow), string(SettingWheelPaging), string(SettingColumnCount), string(SettingFontSize), string(SettingLineHeight),
		string(SettingTypeface), string(SettingLineLength), string(SettingLetterSpacing), string(SettingWordSpacing),
		string(SettingParagraphSpacing), string(SettingMarginInline), string(SettingMarginBlock), string(SettingTextAlign),
		string(SettingHyphenation), string(SettingPalette), string(SettingTextColor), string(SettingBackgroundColor),
		string(SettingFetchAhead), string(SettingFetchBehind),
		string(SettingNotePopups), string(SettingLinkPopups), string(SettingExternalLinkPopups),
		string(SettingAnnouncePages), string(SettingHideInterface),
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
	Typeface           *reader.Typeface
	LineLength         *int
	LetterSpacing      *float64
	WordSpacing        *float64
	ParagraphSpacing   *float64
	MarginInline       *int
	MarginBlock        *int
	TextAlign          *reader.TextAlign
	Hyphenation        *bool
	Palette            *reader.Palette
	TextColor          *string
	BackgroundColor    *string
	FetchAhead         *int
	FetchBehind        *int
	NotePopups         *bool
	LinkPopups         *bool
	ExternalLinkPopups *bool
	AnnouncePages      *bool
	HideInterface      *bool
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
		SetNillableTypeface(changes.Typeface).
		SetNillableLineLength(changes.LineLength).
		SetNillableLetterSpacing(changes.LetterSpacing).
		SetNillableWordSpacing(changes.WordSpacing).
		SetNillableParagraphSpacing(changes.ParagraphSpacing).
		SetNillableMarginInline(changes.MarginInline).
		SetNillableMarginBlock(changes.MarginBlock).
		SetNillableTextAlign(changes.TextAlign).
		SetNillableHyphenation(changes.Hyphenation).
		SetNillablePalette(changes.Palette).
		SetNillableTextColor(lowercase(changes.TextColor)).
		SetNillableBackgroundColor(lowercase(changes.BackgroundColor)).
		SetNillableFetchAhead(changes.FetchAhead).
		SetNillableFetchBehind(changes.FetchBehind).
		SetNillableNotePopups(changes.NotePopups).
		SetNillableLinkPopups(changes.LinkPopups).
		SetNillableExternalLinkPopups(changes.ExternalLinkPopups).
		SetNillableAnnouncePages(changes.AnnouncePages).
		SetNillableHideInterface(changes.HideInterface).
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
		SettingTypeface:           changes.Typeface != nil,
		SettingLineLength:         changes.LineLength != nil,
		SettingLetterSpacing:      changes.LetterSpacing != nil,
		SettingWordSpacing:        changes.WordSpacing != nil,
		SettingParagraphSpacing:   changes.ParagraphSpacing != nil,
		SettingMarginInline:       changes.MarginInline != nil,
		SettingMarginBlock:        changes.MarginBlock != nil,
		SettingTextAlign:          changes.TextAlign != nil,
		SettingHyphenation:        changes.Hyphenation != nil,
		SettingPalette:            changes.Palette != nil,
		SettingTextColor:          changes.TextColor != nil,
		SettingBackgroundColor:    changes.BackgroundColor != nil,
		SettingFetchAhead:         changes.FetchAhead != nil,
		SettingFetchBehind:        changes.FetchBehind != nil,
		SettingNotePopups:         changes.NotePopups != nil,
		SettingLinkPopups:         changes.LinkPopups != nil,
		SettingExternalLinkPopups: changes.ExternalLinkPopups != nil,
		SettingAnnouncePages:      changes.AnnouncePages != nil,
		SettingHideInterface:      changes.HideInterface != nil,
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

// lowercase gives a color the one form it is stored in.
func lowercase(color *string) *string {
	if color == nil {
		return nil
	}
	lowered := strings.ToLower(*color)
	return &lowered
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
		SetNillableTypeface(changes.Typeface).
		SetNillableLineLength(changes.LineLength).
		SetNillableLetterSpacing(changes.LetterSpacing).
		SetNillableWordSpacing(changes.WordSpacing).
		SetNillableParagraphSpacing(changes.ParagraphSpacing).
		SetNillableMarginInline(changes.MarginInline).
		SetNillableMarginBlock(changes.MarginBlock).
		SetNillableTextAlign(changes.TextAlign).
		SetNillableHyphenation(changes.Hyphenation).
		SetNillablePalette(changes.Palette).
		SetNillableTextColor(lowercase(changes.TextColor)).
		SetNillableBackgroundColor(lowercase(changes.BackgroundColor)).
		SetNillableFetchAhead(changes.FetchAhead).
		SetNillableFetchBehind(changes.FetchBehind).
		SetNillableNotePopups(changes.NotePopups).
		SetNillableLinkPopups(changes.LinkPopups).
		SetNillableExternalLinkPopups(changes.ExternalLinkPopups).
		SetNillableAnnouncePages(changes.AnnouncePages).
		SetNillableHideInterface(changes.HideInterface)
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
		case SettingTypeface:
			update.ClearTypeface()
		case SettingLineLength:
			update.ClearLineLength()
		case SettingLetterSpacing:
			update.ClearLetterSpacing()
		case SettingWordSpacing:
			update.ClearWordSpacing()
		case SettingParagraphSpacing:
			update.ClearParagraphSpacing()
		case SettingMarginInline:
			update.ClearMarginInline()
		case SettingMarginBlock:
			update.ClearMarginBlock()
		case SettingTextAlign:
			update.ClearTextAlign()
		case SettingHyphenation:
			update.ClearHyphenation()
		case SettingPalette:
			update.ClearPalette()
		case SettingTextColor:
			update.ClearTextColor()
		case SettingBackgroundColor:
			update.ClearBackgroundColor()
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
		case SettingAnnouncePages:
			update.ClearAnnouncePages()
		case SettingHideInterface:
			update.ClearHideInterface()
		}
	}
	return update.Save(ctx)
}

// DeleteProfile removes one of a user's profiles. A device that used it asks
// for a profile again the next time a book opens there.
func DeleteProfile(ctx context.Context, client *ent.Client, profile *ent.ReaderProfile) error {
	return client.ReaderProfile.DeleteOne(profile).Exec(ctx)
}
