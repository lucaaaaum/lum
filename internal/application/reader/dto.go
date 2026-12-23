package reader

import (
	"github.com/google/uuid"

	"lum/ent"
	"lum/internal/domain/documents"
	"lum/internal/domain/reader"
)

type ProfileDto struct {
	Id                 uuid.UUID             `json:"id" doc:"Unique identifier of the profile (UUIDv7)"`
	Name               string                `json:"name" doc:"Name the user gave the profile, such as the device it is for"`
	Flow               ProfileFlowDto        `json:"flow" doc:"How the reader moves through a book: pages turned one at a time, or continuous scrolling"`
	WheelPaging        ProfileWheelPagingDto `json:"wheel_paging" doc:"Which page turning the mouse wheel down shows while the reader turns pages: the next one, the previous one, or none; scrolling leaves the wheel to the browser"`
	ColumnCount        ProfileColumnCountDto `json:"column_count" doc:"How many columns of text, or pages of a fixed layout such as a PDF, show at once at most, while the reader turns pages; a screen too small for them shows fewer"`
	FontSize           ProfileFontSizeDto    `json:"font_size" doc:"Size of the text, as a percentage of the default size, which follows the browser's; a fixed layout, such as a PDF, ignores it"`
	LineHeight         ProfileLineHeightDto  `json:"line_height" doc:"Distance between the lines of text, as a multiple of its size (CSS line-height); a fixed layout, such as a PDF, ignores it"`
	Typeface           ProfileTypefaceDto    `json:"typeface" doc:"Typeface of the text: the system's serif or sans serif, one lum brings, or the one the book chose; a fixed layout, such as a PDF, ignores it"`
	LineLength         ProfileLineLengthDto  `json:"line_length" doc:"Longest line of a column, in characters (CSS ch); a fixed layout, such as a PDF, ignores it"`
	LetterSpacing      ProfileSpacingDto     `json:"letter_spacing" doc:"Space added between letters, as a multiple of the size of the text; 0 leaves the book's own; a fixed layout, such as a PDF, ignores it"`
	WordSpacing        ProfileSpacingDto     `json:"word_spacing" doc:"Space added between words, as a multiple of the size of the text; 0 leaves the book's own; a fixed layout, such as a PDF, ignores it"`
	ParagraphSpacing   ProfileSpacingDto     `json:"paragraph_spacing" doc:"Space after each paragraph, as a multiple of the size of the text; 0 leaves the book's own; a fixed layout, such as a PDF, ignores it"`
	MarginInline       ProfileMarginDto      `json:"margin_inline" doc:"Space on each side of a column, in CSS pixels, so two columns are twice as far apart; a fixed layout, such as a PDF, ignores it"`
	MarginBlock        ProfileMarginDto      `json:"margin_block" doc:"Space above and below the text, in CSS pixels; a fixed layout, such as a PDF, ignores it"`
	TextAlign          ProfileTextAlignDto   `json:"text_align" doc:"How lines are aligned: at their start, or justified, which always hyphenates; a fixed layout, such as a PDF, ignores it"`
	Hyphenation        ProfileSwitchDto      `json:"hyphenation" doc:"Whether words are hyphenated at the end of lines aligned at their start; justified lines always are; a fixed layout, such as a PDF, ignores it"`
	Palette            ProfilePaletteDto     `json:"palette" doc:"Colors of the text and the page: a ready pair, or custom, which takes text_color and background_color"`
	TextColor          ProfileColorDto       `json:"text_color" doc:"Color of the text in the custom palette, an sRGB color in CSS hexadecimal notation, such as #221e19"`
	BackgroundColor    ProfileColorDto       `json:"background_color" doc:"Color of the page in the custom palette, an sRGB color in CSS hexadecimal notation, such as #f8f2e6"`
	FetchAhead         ProfilePagesDto       `json:"fetch_ahead" doc:"How many pages forward the reader fetches beyond the one shown, a page being a screen when scrolling; never more than the instance allows"`
	FetchBehind        ProfilePagesDto       `json:"fetch_behind" doc:"How many pages back the reader fetches beyond the one shown, a page being a screen when scrolling; never more than the instance allows"`
	NotePopups         ProfileSwitchDto      `json:"note_popups" doc:"Whether pointing at a footnote reference shows the note in a popup"`
	LinkPopups         ProfileSwitchDto      `json:"link_popups" doc:"Whether pointing at a link to another part of the book previews where it leads in a popup"`
	ExternalLinkPopups ProfileSwitchDto      `json:"external_link_popups" doc:"Whether pointing at a link outside the book shows where it leads in a popup"`
	AnnouncePages      ProfileSwitchDto      `json:"announce_pages" doc:"Whether each page turned to is announced to screen readers, with where in the chapter it is"`
	HideInterface      ProfileSwitchDto      `json:"hide_interface" doc:"Whether the reader opens with its interface hidden, showing only the book until the user brings the interface back"`
}

type ProfileFlowDto struct {
	Value      reader.Flow `json:"value" enum:"paged,scrolled"`
	Customized bool        `json:"customized" doc:"Whether the profile sets this setting; otherwise it takes its default"`
}

type ProfileWheelPagingDto struct {
	Value      reader.WheelPaging `json:"value" enum:"forward,backward,off"`
	Customized bool               `json:"customized" doc:"Whether the profile sets this setting; otherwise it takes its default"`
}

type ProfileColumnCountDto struct {
	Value      int  `json:"value" minimum:"1" maximum:"4"`
	Customized bool `json:"customized" doc:"Whether the profile sets this setting; otherwise it takes its default"`
}

type ProfileFontSizeDto struct {
	Value      int  `json:"value" minimum:"1"`
	Customized bool `json:"customized" doc:"Whether the profile sets this setting; otherwise it takes its default"`
}

type ProfileLineHeightDto struct {
	Value      float64 `json:"value" minimum:"1"`
	Customized bool    `json:"customized" doc:"Whether the profile sets this setting; otherwise it takes its default"`
}

type ProfileTypefaceDto struct {
	Value      reader.Typeface `json:"value" enum:"serif,sans_serif,literata,atkinson_hyperlegible,open_dyslexic,publisher"`
	Customized bool            `json:"customized" doc:"Whether the profile sets this setting; otherwise it takes its default"`
}

type ProfileLineLengthDto struct {
	Value      int  `json:"value" minimum:"1"`
	Customized bool `json:"customized" doc:"Whether the profile sets this setting; otherwise it takes its default"`
}

type ProfileSpacingDto struct {
	Value      float64 `json:"value" minimum:"0"`
	Customized bool    `json:"customized" doc:"Whether the profile sets this setting; otherwise it takes its default"`
}

type ProfileMarginDto struct {
	Value      int  `json:"value" minimum:"0"`
	Customized bool `json:"customized" doc:"Whether the profile sets this setting; otherwise it takes its default"`
}

type ProfileTextAlignDto struct {
	Value      reader.TextAlign `json:"value" enum:"start,justify"`
	Customized bool             `json:"customized" doc:"Whether the profile sets this setting; otherwise it takes its default"`
}

type ProfilePaletteDto struct {
	Value      reader.Palette `json:"value" enum:"paper,white,sepia,night,custom"`
	Customized bool           `json:"customized" doc:"Whether the profile sets this setting; otherwise it takes its default"`
}

type ProfileColorDto struct {
	Value      string `json:"value" pattern:"^#[0-9a-fA-F]{6}$"`
	Customized bool   `json:"customized" doc:"Whether the profile sets this setting; otherwise it takes its default"`
}

type ProfileSwitchDto struct {
	Value      bool `json:"value"`
	Customized bool `json:"customized" doc:"Whether the profile sets this setting; otherwise it takes its default"`
}

type ProfilePagesDto struct {
	Value      int  `json:"value" minimum:"0"`
	Customized bool `json:"customized" doc:"Whether the profile sets this setting; otherwise it takes the user's own setting"`
}

// ProfileFromEntity shows each setting in force: the profile's own, else the
// System Default, or, for how far the reader fetches, the user's setting,
// never more than the instance's limit.
func ProfileFromEntity(profile *ent.ReaderProfile, account *ent.UserSettings, limit documents.ReaderFetch) *ProfileDto {
	defaults := reader.SystemDefault()
	fetch := limit.Within(
		firstOf(profile.FetchAhead, account.ReaderFetchAhead),
		firstOf(profile.FetchBehind, account.ReaderFetchBehind),
	)
	return &ProfileDto{
		Id:                 profile.ID,
		Name:               profile.Name,
		Flow:               ProfileFlowDto{Value: valueOr(profile.Flow, defaults.Flow), Customized: profile.Flow != nil},
		WheelPaging:        ProfileWheelPagingDto{Value: valueOr(profile.WheelPaging, defaults.WheelPaging), Customized: profile.WheelPaging != nil},
		ColumnCount:        ProfileColumnCountDto{Value: valueOr(profile.ColumnCount, defaults.ColumnCount), Customized: profile.ColumnCount != nil},
		FontSize:           ProfileFontSizeDto{Value: valueOr(profile.FontSize, defaults.FontSize), Customized: profile.FontSize != nil},
		LineHeight:         ProfileLineHeightDto{Value: valueOr(profile.LineHeight, defaults.LineHeight), Customized: profile.LineHeight != nil},
		Typeface:           ProfileTypefaceDto{Value: valueOr(profile.Typeface, defaults.Typeface), Customized: profile.Typeface != nil},
		LineLength:         ProfileLineLengthDto{Value: valueOr(profile.LineLength, defaults.LineLength), Customized: profile.LineLength != nil},
		LetterSpacing:      ProfileSpacingDto{Value: valueOr(profile.LetterSpacing, defaults.LetterSpacing), Customized: profile.LetterSpacing != nil},
		WordSpacing:        ProfileSpacingDto{Value: valueOr(profile.WordSpacing, defaults.WordSpacing), Customized: profile.WordSpacing != nil},
		ParagraphSpacing:   ProfileSpacingDto{Value: valueOr(profile.ParagraphSpacing, defaults.ParagraphSpacing), Customized: profile.ParagraphSpacing != nil},
		MarginInline:       ProfileMarginDto{Value: valueOr(profile.MarginInline, defaults.MarginInline), Customized: profile.MarginInline != nil},
		MarginBlock:        ProfileMarginDto{Value: valueOr(profile.MarginBlock, defaults.MarginBlock), Customized: profile.MarginBlock != nil},
		TextAlign:          ProfileTextAlignDto{Value: valueOr(profile.TextAlign, defaults.TextAlign), Customized: profile.TextAlign != nil},
		Hyphenation:        switchOf(profile.Hyphenation, defaults.Hyphenation),
		Palette:            ProfilePaletteDto{Value: valueOr(profile.Palette, defaults.Palette), Customized: profile.Palette != nil},
		TextColor:          ProfileColorDto{Value: valueOr(profile.TextColor, defaults.TextColor), Customized: profile.TextColor != nil},
		BackgroundColor:    ProfileColorDto{Value: valueOr(profile.BackgroundColor, defaults.BackgroundColor), Customized: profile.BackgroundColor != nil},
		FetchAhead:         ProfilePagesDto{Value: fetch.Ahead, Customized: profile.FetchAhead != nil},
		FetchBehind:        ProfilePagesDto{Value: fetch.Behind, Customized: profile.FetchBehind != nil},
		NotePopups:         switchOf(profile.NotePopups, defaults.NotePopups),
		LinkPopups:         switchOf(profile.LinkPopups, defaults.LinkPopups),
		ExternalLinkPopups: switchOf(profile.ExternalLinkPopups, defaults.ExternalLinkPopups),
		AnnouncePages:      switchOf(profile.AnnouncePages, defaults.AnnouncePages),
		HideInterface:      switchOf(profile.HideInterface, defaults.HideInterface),
	}
}

func firstOf(values ...*int) *int {
	for _, value := range values {
		if value != nil {
			return value
		}
	}
	return nil
}

func valueOr[T any](value *T, fallback T) T {
	if value == nil {
		return fallback
	}
	return *value
}

func switchOf(value *bool, fallback bool) ProfileSwitchDto {
	return ProfileSwitchDto{Value: valueOr(value, fallback), Customized: value != nil}
}
