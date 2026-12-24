package users

import (
	"github.com/google/uuid"

	"lum/ent"
	"lum/internal/domain/auth"
	"lum/internal/domain/display"
	"lum/internal/domain/documents"
	"lum/internal/domain/keyboard"
	"lum/internal/domain/sharing"
)

type UserDto struct {
	Id       uuid.UUID `json:"id" doc:"Unique identifier of the user (UUIDv7)"`
	Username string    `json:"username" doc:"Login name, normalized to lowercase (PRECIS UsernameCaseMapped, RFC 8265)"`
	Name     string    `json:"name,omitempty" doc:"Real name of the person, in natural order"`
	Bio      string    `json:"bio,omitempty" doc:"Short biography written by the user"`
	Role     auth.Role `json:"role" enum:"admin,member" doc:"admin manages the instance's accounts; every other user is a member"`
}

func FromEntity(u *ent.User) *UserDto {
	return &UserDto{
		Id:       u.ID,
		Username: u.Username,
		Name:     u.Name,
		Bio:      u.Bio,
		Role:     u.Role,
	}
}

type SettingsDto struct {
	DefaultDocumentVisibility        sharing.Visibility  `json:"default_document_visibility" enum:"private,public" doc:"Visibility a new document gets when its upload does not choose one"`
	DefaultDocumentDownloadable      bool                `json:"default_document_downloadable" doc:"Whether a new document may be downloaded whole by those who see it; applies only when the instance leaves the choice to owners (LUM_DOCUMENT_DOWNLOAD=owner_choice)"`
	DefaultDocumentOthersMayIdentify bool                `json:"default_document_others_may_identify" doc:"Whether the others who see a new document may tell lum which book it is; applies only when the instance leaves the choice to owners (LUM_DOCUMENT_IDENTIFICATION=owner_choice)"`
	ProfileVisibility                sharing.Visibility  `json:"profile_visibility" enum:"private,public" doc:"Whether other users see this account; applies only when the instance lets users choose (LUM_USER_VISIBILITY=user_choice)"`
	DefaultReadingVisibility         sharing.Visibility  `json:"default_reading_visibility" enum:"private,public" doc:"Visibility a new reading gets, which says whether the users who see a document see the user's status, rating and progress on it; applies only when the instance lets users choose (LUM_READING_VISIBILITY=user_choice)"`
	DefaultAnnotationVisibility      sharing.Visibility  `json:"default_annotation_visibility" enum:"private,public" doc:"Visibility a new highlight gets when its creation does not choose one: private (the user alone) or public (every user who sees the document and the account); applies only when the instance lets users choose (LUM_ANNOTATION_VISIBILITY=user_choice)"`
	DefaultShelfVisibility           sharing.Visibility  `json:"default_shelf_visibility" enum:"private,public" doc:"Visibility a new shelf gets when its creation does not choose one: private (the user alone) or public (every user who sees the account)"`
	ResumeAbandonedReadings          bool                `json:"resume_abandoned_readings" doc:"Whether opening a document the user abandoned marks it as being read again"`
	NewCollectionsOfBook             bool                `json:"new_collections_of_book" doc:"Whether a highlight group created while reading belongs to that document alone unless the user says otherwise"`
	ReaderFetchAhead                 int                 `json:"reader_fetch_ahead" minimum:"0" doc:"How many pages forward the reader fetches beyond the one shown, a page being a screen when scrolling: the user's choice, or the instance limit when it is smaller or the user chose none"`
	ReaderFetchBehind                int                 `json:"reader_fetch_behind" minimum:"0" doc:"How many pages back the reader fetches beyond the one shown, a page being a screen when scrolling: the user's choice, or the instance limit when it is smaller or the user chose none"`
	SingleKeyShortcuts               bool                `json:"single_key_shortcuts" doc:"Whether keyboard shortcuts of a single character (a letter, a digit or a punctuation mark, with no modifier) work; turning them off leaves only those the user gave a modifier, such as Alt+t (WCAG 2.1.4)"`
	ShortcutKeys                     keyboard.Keys       `json:"shortcut_keys" doc:"The keys the user chose for the interface's actions, by action, such as {\"contents\": \"Alt+t\"} or {\"go_documents\": \"g d\"}; an action left out keeps the interface's default"`
	Motion                           display.Motion      `json:"motion" enum:"system,reduce,full" doc:"How much the interface moves (page turns, transitions, animated decorations): system follows the device's reduced motion setting, reduce keeps changes instant or short fades, full animates"`
	Theme                            display.Theme       `json:"theme" enum:"paper,desk,cabinet,plain" doc:"The look of the interface, which never changes its layout: paper (the default) is paper on one scale of elevation with glass on the floating bars, desk is a card-catalog desk with felt, folder tabs and catalog cards, cabinet is a reading cabinet with a bookcase of oak by day and walnut at night, stitched leather and paper labels, plain is the flat look lum had before its themes"`
	ColorScheme                      display.ColorScheme `json:"color_scheme" enum:"system,light,dark" doc:"Whether the interface is drawn light or dark: system (the default) follows the device's setting, light and dark fix it whatever the device says"`
	BookView                         display.BookView    `json:"book_view" enum:"front,above,above_turned,side,side_perspective" doc:"The angle the books on a shelf are seen from: front (the default) shows the cover alone, above looks down on the top of the pages, above_turned looks down on a book turned a little, showing the top and the side of its pages, side shows the side of the pages with the cover level, side_perspective is side with perspective"`
	InterfaceLanguage                string              `json:"interface_language,omitempty" doc:"The language the interface speaks to the user, as a BCP 47 tag such as pt-BR; absent when the user left it to each device, which follows the language chosen on it before signing in, else the browser's"`
}

// SettingsFromEntity shows what the reader fetches under the instance limit,
// never more, while the user's own choice stays saved as they made it.
func SettingsFromEntity(s *ent.UserSettings, limit documents.ReaderFetch) *SettingsDto {
	fetch := limit.Within(s.ReaderFetchAhead, s.ReaderFetchBehind)
	return &SettingsDto{
		DefaultDocumentVisibility:        s.DefaultDocumentVisibility,
		DefaultDocumentDownloadable:      s.DefaultDocumentDownloadable,
		DefaultDocumentOthersMayIdentify: s.DefaultDocumentOthersMayIdentify,
		ProfileVisibility:                s.ProfileVisibility,
		DefaultReadingVisibility:         s.DefaultReadingVisibility,
		DefaultAnnotationVisibility:      s.DefaultAnnotationVisibility,
		DefaultShelfVisibility:           s.DefaultShelfVisibility,
		ResumeAbandonedReadings:          s.ResumeAbandonedReadings,
		NewCollectionsOfBook:             s.NewCollectionsOfBook,
		ReaderFetchAhead:                 fetch.Ahead,
		ReaderFetchBehind:                fetch.Behind,
		SingleKeyShortcuts:               s.SingleKeyShortcuts,
		ShortcutKeys:                     keysOrNone(s.ShortcutKeys),
		Motion:                           s.Motion,
		Theme:                            s.Theme,
		ColorScheme:                      s.ColorScheme,
		BookView:                         s.BookView,
		InterfaceLanguage:                valueOrEmpty(s.InterfaceLanguage),
	}
}

func keysOrNone(keys keyboard.Keys) keyboard.Keys {
	if keys == nil {
		return keyboard.Keys{}
	}
	return keys
}

func valueOrEmpty(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// UserSummaryDto names an account where another record shows who it belongs
// to.
type UserSummaryDto struct {
	Id       uuid.UUID `json:"id" doc:"Unique identifier of the user (UUIDv7)"`
	Username string    `json:"username" doc:"Login name, normalized to lowercase (PRECIS UsernameCaseMapped, RFC 8265)"`
	Name     string    `json:"name,omitempty" doc:"Real name of the person, in natural order"`
}

func SummaryFromEntity(u *ent.User) *UserSummaryDto {
	return &UserSummaryDto{Id: u.ID, Username: u.Username, Name: u.Name}
}
