package users

import (
	"context"

	"github.com/google/uuid"

	"lum/ent"
	"lum/ent/usersettings"
	"lum/internal/domain/display"
	"lum/internal/domain/documents"
	"lum/internal/domain/keyboard"
	"lum/internal/domain/sharing"
)

// Settings returns the settings of a user, with every default when none were
// ever saved, as for accounts created before settings existed.
func Settings(ctx context.Context, client *ent.Client, userId uuid.UUID) (*ent.UserSettings, error) {
	settings, err := client.UserSettings.Query().Where(usersettings.UserID(userId)).Only(ctx)
	if ent.IsNotFound(err) {
		return defaultSettings(userId), nil
	}
	return settings, err
}

func defaultSettings(userId uuid.UUID) *ent.UserSettings {
	return &ent.UserSettings{
		UserID:                      userId,
		DefaultDocumentVisibility:   sharing.Private,
		DefaultDocumentDownloadable: true,
		ProfileVisibility:           sharing.Private,
		DefaultReadingVisibility:    sharing.Private,
		DefaultAnnotationVisibility: sharing.Private,
		DefaultShelfVisibility:      sharing.Private,
		ResumeAbandonedReadings:     true,
		SingleKeyShortcuts:          true,
		Motion:                      display.MotionSystem,
		Theme:                       display.ThemePaper,
		ColorScheme:                 display.ColorSchemeSystem,
		BookView:                    display.BookViewFront,
	}
}

// SettingsChanges holds the settings a user changes; nil fields stay as they
// are.
type SettingsChanges struct {
	DefaultDocumentVisibility        *sharing.Visibility
	DefaultDocumentDownloadable      *bool
	DefaultDocumentOthersMayIdentify *bool
	ProfileVisibility                *sharing.Visibility
	DefaultReadingVisibility         *sharing.Visibility
	DefaultAnnotationVisibility      *sharing.Visibility
	DefaultShelfVisibility           *sharing.Visibility
	ResumeAbandonedReadings          *bool
	NewCollectionsOfBook             *bool
	ReaderFetchAhead                 *int
	ReaderFetchBehind                *int
	SingleKeyShortcuts               *bool
	Motion                           *display.Motion
	Theme                            *display.Theme
	ColorScheme                      *display.ColorScheme
	BookView                         *display.BookView
	// ShortcutKeys replaces every key the user chose; an empty map brings
	// every action back to its default.
	ShortcutKeys *keyboard.Keys
	// InterfaceLanguage is a canonical BCP 47 tag, or empty to leave the
	// language to each device.
	InterfaceLanguage *string
}

// UpdateSettings applies changes to a user's settings, saving them for the
// first time when none were. It refuses, as a whole, a reader fetch above the
// instance's limit, which the reader would never get, and shortcuts that are
// not valid.
func UpdateSettings(ctx context.Context, client *ent.Client, userId uuid.UUID, changes SettingsChanges, limit documents.ReaderFetch) (*ent.UserSettings, error) {
	if !limit.Allows(changes.ReaderFetchAhead, changes.ReaderFetchBehind) {
		return nil, documents.ErrAboveReaderFetchLimit
	}
	if changes.ShortcutKeys != nil {
		if err := changes.ShortcutKeys.Validate(); err != nil {
			return nil, err
		}
	}
	settings, err := client.UserSettings.Query().Where(usersettings.UserID(userId)).Only(ctx)
	if ent.IsNotFound(err) {
		return client.UserSettings.Create().
			SetUserID(userId).
			SetNillableDefaultDocumentVisibility(changes.DefaultDocumentVisibility).
			SetNillableDefaultDocumentDownloadable(changes.DefaultDocumentDownloadable).
			SetNillableDefaultDocumentOthersMayIdentify(changes.DefaultDocumentOthersMayIdentify).
			SetNillableProfileVisibility(changes.ProfileVisibility).
			SetNillableDefaultReadingVisibility(changes.DefaultReadingVisibility).
			SetNillableDefaultAnnotationVisibility(changes.DefaultAnnotationVisibility).
			SetNillableDefaultShelfVisibility(changes.DefaultShelfVisibility).
			SetNillableResumeAbandonedReadings(changes.ResumeAbandonedReadings).
			SetNillableNewCollectionsOfBook(changes.NewCollectionsOfBook).
			SetNillableReaderFetchAhead(changes.ReaderFetchAhead).
			SetNillableReaderFetchBehind(changes.ReaderFetchBehind).
			SetNillableSingleKeyShortcuts(changes.SingleKeyShortcuts).
			SetNillableMotion(changes.Motion).
			SetNillableTheme(changes.Theme).
			SetNillableColorScheme(changes.ColorScheme).
			SetNillableBookView(changes.BookView).
			SetShortcutKeys(chosenKeys(changes.ShortcutKeys)).
			SetNillableInterfaceLanguage(chosenLanguage(changes.InterfaceLanguage)).
			Save(ctx)
	}
	if err != nil {
		return nil, err
	}
	update := settings.Update().
		SetNillableDefaultDocumentVisibility(changes.DefaultDocumentVisibility).
		SetNillableDefaultDocumentDownloadable(changes.DefaultDocumentDownloadable).
		SetNillableDefaultDocumentOthersMayIdentify(changes.DefaultDocumentOthersMayIdentify).
		SetNillableProfileVisibility(changes.ProfileVisibility).
		SetNillableDefaultReadingVisibility(changes.DefaultReadingVisibility).
		SetNillableDefaultAnnotationVisibility(changes.DefaultAnnotationVisibility).
		SetNillableDefaultShelfVisibility(changes.DefaultShelfVisibility).
		SetNillableResumeAbandonedReadings(changes.ResumeAbandonedReadings).
		SetNillableNewCollectionsOfBook(changes.NewCollectionsOfBook).
		SetNillableReaderFetchAhead(changes.ReaderFetchAhead).
		SetNillableReaderFetchBehind(changes.ReaderFetchBehind).
		SetNillableSingleKeyShortcuts(changes.SingleKeyShortcuts).
		SetNillableMotion(changes.Motion).
		SetNillableTheme(changes.Theme).
		SetNillableColorScheme(changes.ColorScheme).
		SetNillableBookView(changes.BookView)
	if changes.ShortcutKeys != nil {
		update.SetShortcutKeys(*changes.ShortcutKeys)
	}
	if changes.InterfaceLanguage != nil && *changes.InterfaceLanguage == "" {
		update.ClearInterfaceLanguage()
	} else {
		update.SetNillableInterfaceLanguage(changes.InterfaceLanguage)
	}
	return update.Save(ctx)
}

func chosenKeys(keys *keyboard.Keys) keyboard.Keys {
	if keys == nil {
		return keyboard.Keys{}
	}
	return *keys
}

func chosenLanguage(language *string) *string {
	if language == nil || *language == "" {
		return nil
	}
	return language
}
