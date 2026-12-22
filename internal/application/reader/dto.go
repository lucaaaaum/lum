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
	ColumnCount        ProfileColumnCountDto `json:"column_count" doc:"How many columns of text a page shows at most, while the reader turns pages; a screen too narrow for them shows fewer, and a fixed layout, such as a PDF, ignores it"`
	FontSize           ProfileFontSizeDto    `json:"font_size" doc:"Size of the text, as a percentage of the default size, which follows the browser's; a fixed layout, such as a PDF, ignores it"`
	LineHeight         ProfileLineHeightDto  `json:"line_height" doc:"Distance between the lines of text, as a multiple of its size (CSS line-height); a fixed layout, such as a PDF, ignores it"`
	FetchAhead         ProfilePagesDto       `json:"fetch_ahead" doc:"How many pages forward the reader fetches beyond the one shown, a page being a screen when scrolling; never more than the instance allows"`
	FetchBehind        ProfilePagesDto       `json:"fetch_behind" doc:"How many pages back the reader fetches beyond the one shown, a page being a screen when scrolling; never more than the instance allows"`
	NotePopups         ProfileSwitchDto      `json:"note_popups" doc:"Whether pointing at a footnote reference shows the note in a popup"`
	LinkPopups         ProfileSwitchDto      `json:"link_popups" doc:"Whether pointing at a link to another part of the book previews where it leads in a popup"`
	ExternalLinkPopups ProfileSwitchDto      `json:"external_link_popups" doc:"Whether pointing at a link outside the book shows where it leads in a popup"`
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
	flow := defaults.Flow
	if profile.Flow != nil {
		flow = *profile.Flow
	}
	wheel := defaults.WheelPaging
	if profile.WheelPaging != nil {
		wheel = *profile.WheelPaging
	}
	columnCount := defaults.ColumnCount
	if profile.ColumnCount != nil {
		columnCount = *profile.ColumnCount
	}
	fontSize := defaults.FontSize
	if profile.FontSize != nil {
		fontSize = *profile.FontSize
	}
	lineHeight := defaults.LineHeight
	if profile.LineHeight != nil {
		lineHeight = *profile.LineHeight
	}
	fetch := limit.Within(
		firstOf(profile.FetchAhead, account.ReaderFetchAhead),
		firstOf(profile.FetchBehind, account.ReaderFetchBehind),
	)
	return &ProfileDto{
		Id:                 profile.ID,
		Name:               profile.Name,
		Flow:               ProfileFlowDto{Value: flow, Customized: profile.Flow != nil},
		WheelPaging:        ProfileWheelPagingDto{Value: wheel, Customized: profile.WheelPaging != nil},
		ColumnCount:        ProfileColumnCountDto{Value: columnCount, Customized: profile.ColumnCount != nil},
		FontSize:           ProfileFontSizeDto{Value: fontSize, Customized: profile.FontSize != nil},
		LineHeight:         ProfileLineHeightDto{Value: lineHeight, Customized: profile.LineHeight != nil},
		FetchAhead:         ProfilePagesDto{Value: fetch.Ahead, Customized: profile.FetchAhead != nil},
		FetchBehind:        ProfilePagesDto{Value: fetch.Behind, Customized: profile.FetchBehind != nil},
		NotePopups:         switchOf(profile.NotePopups, defaults.NotePopups),
		LinkPopups:         switchOf(profile.LinkPopups, defaults.LinkPopups),
		ExternalLinkPopups: switchOf(profile.ExternalLinkPopups, defaults.ExternalLinkPopups),
	}
}

func switchOf(value *bool, fallback bool) ProfileSwitchDto {
	if value == nil {
		return ProfileSwitchDto{Value: fallback}
	}
	return ProfileSwitchDto{Value: *value, Customized: true}
}

func firstOf(values ...*int) *int {
	for _, value := range values {
		if value != nil {
			return value
		}
	}
	return nil
}
