package handlers

import (
	"context"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"lum/ent"
	appreader "lum/internal/application/reader"
	"lum/internal/application/system"
	"lum/internal/application/uow"
	"lum/internal/application/users"
	"lum/internal/domain/documents"
	"lum/internal/domain/reader"
)

type ReaderProfilesHandler struct {
	uow        *uow.Manager
	configured system.Configured
}

func NewReaderProfilesHandler(uow *uow.Manager, configured system.Configured) *ReaderProfilesHandler {
	return &ReaderProfilesHandler{uow: uow, configured: configured}
}

type ReaderProfileResponse struct {
	Body *appreader.ProfileDto
}

type GetReaderProfileRequest struct {
	ProfileId uuid.UUID `path:"profile_id" doc:"Unique identifier of the profile (UUIDv7)"`
}

type CreateReaderProfileRequest struct {
	Body struct {
		Name               string              `json:"name" minLength:"1" maxLength:"100" doc:"Name of the profile, such as the device it is for; unique among the user's profiles"`
		Flow               *reader.Flow        `json:"flow,omitempty" enum:"paged,scrolled" doc:"How the reader moves through a book; left out, the profile takes the default, pages"`
		WheelPaging        *reader.WheelPaging `json:"wheel_paging,omitempty" enum:"forward,backward,off" doc:"Which page turning the mouse wheel down shows while the reader turns pages; left out, the profile takes the default, the next one"`
		ColumnCount        *int                `json:"column_count,omitempty" minimum:"1" maximum:"4" doc:"How many columns of text, or pages of a fixed layout such as a PDF, show at once at most, while the reader turns pages; left out, the profile takes the default, 2"`
		FontSize           *int                `json:"font_size,omitempty" minimum:"1" doc:"Size of the text, as a percentage of the default size; left out, the profile takes the default, 100"`
		LineHeight         *float64            `json:"line_height,omitempty" minimum:"1" doc:"Distance between the lines of text, as a multiple of its size (CSS line-height); left out, the profile takes the default, 1.5"`
		Typeface           *reader.Typeface    `json:"typeface,omitempty" enum:"serif,sans_serif,literata,atkinson_hyperlegible,open_dyslexic,publisher" doc:"Typeface of the text: the system's serif or sans serif, one lum brings, or the one the book chose; left out, the profile takes the default, the system's serif"`
		LineLength         *int                `json:"line_length,omitempty" minimum:"1" doc:"Longest line of a column, in characters (CSS ch); left out, the profile takes the default, 60"`
		LetterSpacing      *float64            `json:"letter_spacing,omitempty" minimum:"0" doc:"Space added between letters, as a multiple of the size of the text; 0 leaves the book's own; left out, the profile takes the default, 0"`
		WordSpacing        *float64            `json:"word_spacing,omitempty" minimum:"0" doc:"Space added between words, as a multiple of the size of the text; 0 leaves the book's own; left out, the profile takes the default, 0"`
		ParagraphSpacing   *float64            `json:"paragraph_spacing,omitempty" minimum:"0" doc:"Space after each paragraph, as a multiple of the size of the text; 0 leaves the book's own; left out, the profile takes the default, 0"`
		MarginInline       *int                `json:"margin_inline,omitempty" minimum:"0" doc:"Space on each side of a column, in CSS pixels, so two columns are twice as far apart; left out, the profile takes the default, 24"`
		MarginBlock        *int                `json:"margin_block,omitempty" minimum:"0" doc:"Space above and below the text, in CSS pixels; left out, the profile takes the default, 32"`
		TextAlign          *reader.TextAlign   `json:"text_align,omitempty" enum:"start,justify" doc:"How lines are aligned: at their start, or justified, which always hyphenates; left out, the profile takes the default, start"`
		Hyphenation        *bool               `json:"hyphenation,omitempty" doc:"Whether words are hyphenated at the end of lines aligned at their start; justified lines always are; left out, the profile takes the default, off"`
		Palette            *reader.Palette     `json:"palette,omitempty" enum:"paper,white,sepia,night,custom" doc:"Colors of the text and the page: a ready pair, or custom, which takes text_color and background_color; left out, the profile takes the default, paper"`
		TextColor          *string             `json:"text_color,omitempty" pattern:"^#[0-9a-fA-F]{6}$" doc:"Color of the text in the custom palette, an sRGB color in CSS hexadecimal notation, such as #221e19; left out, the profile takes the default, #221e19"`
		BackgroundColor    *string             `json:"background_color,omitempty" pattern:"^#[0-9a-fA-F]{6}$" doc:"Color of the page in the custom palette, an sRGB color in CSS hexadecimal notation, such as #f8f2e6; left out, the profile takes the default, #f8f2e6"`
		FetchAhead         *int                `json:"fetch_ahead,omitempty" minimum:"0" doc:"How many pages forward the reader fetches beyond the one shown; left out, the profile takes the user's own setting. More than the instance allows answers 422"`
		FetchBehind        *int                `json:"fetch_behind,omitempty" minimum:"0" doc:"How many pages back the reader fetches beyond the one shown; left out, the profile takes the user's own setting. More than the instance allows answers 422"`
		NotePopups         *bool               `json:"note_popups,omitempty" doc:"Whether pointing at a footnote reference shows the note in a popup; left out, the profile takes the default, on"`
		LinkPopups         *bool               `json:"link_popups,omitempty" doc:"Whether pointing at a link to another part of the book previews where it leads; left out, the profile takes the default, on"`
		ExternalLinkPopups *bool               `json:"external_link_popups,omitempty" doc:"Whether pointing at a link outside the book shows where it leads; left out, the profile takes the default, on"`
		AnnouncePages      *bool               `json:"announce_pages,omitempty" doc:"Whether each page turned to is announced to screen readers; left out, the profile takes the default, on"`
		HideInterface      *bool               `json:"hide_interface,omitempty" doc:"Whether the reader opens with its interface hidden, showing only the book; left out, the profile takes the default, off"`
	}
}

type UpdateReaderProfileRequest struct {
	ProfileId uuid.UUID `path:"profile_id" doc:"Unique identifier of the profile (UUIDv7)"`
	Body      struct {
		Name               *string             `json:"name,omitempty" minLength:"1" maxLength:"100" doc:"Name of the profile, such as the device it is for; unique among the user's profiles"`
		Flow               *reader.Flow        `json:"flow,omitempty" enum:"paged,scrolled" doc:"How the reader moves through a book"`
		WheelPaging        *reader.WheelPaging `json:"wheel_paging,omitempty" enum:"forward,backward,off" doc:"Which page turning the mouse wheel down shows while the reader turns pages"`
		ColumnCount        *int                `json:"column_count,omitempty" minimum:"1" maximum:"4" doc:"How many columns of text, or pages of a fixed layout such as a PDF, show at once at most, while the reader turns pages"`
		FontSize           *int                `json:"font_size,omitempty" minimum:"1" doc:"Size of the text, as a percentage of the default size"`
		LineHeight         *float64            `json:"line_height,omitempty" minimum:"1" doc:"Distance between the lines of text, as a multiple of its size (CSS line-height)"`
		Typeface           *reader.Typeface    `json:"typeface,omitempty" enum:"serif,sans_serif,literata,atkinson_hyperlegible,open_dyslexic,publisher" doc:"Typeface of the text: the system's serif or sans serif, one lum brings, or the one the book chose"`
		LineLength         *int                `json:"line_length,omitempty" minimum:"1" doc:"Longest line of a column, in characters (CSS ch)"`
		LetterSpacing      *float64            `json:"letter_spacing,omitempty" minimum:"0" doc:"Space added between letters, as a multiple of the size of the text; 0 leaves the book's own"`
		WordSpacing        *float64            `json:"word_spacing,omitempty" minimum:"0" doc:"Space added between words, as a multiple of the size of the text; 0 leaves the book's own"`
		ParagraphSpacing   *float64            `json:"paragraph_spacing,omitempty" minimum:"0" doc:"Space after each paragraph, as a multiple of the size of the text; 0 leaves the book's own"`
		MarginInline       *int                `json:"margin_inline,omitempty" minimum:"0" doc:"Space on each side of a column, in CSS pixels, so two columns are twice as far apart"`
		MarginBlock        *int                `json:"margin_block,omitempty" minimum:"0" doc:"Space above and below the text, in CSS pixels"`
		TextAlign          *reader.TextAlign   `json:"text_align,omitempty" enum:"start,justify" doc:"How lines are aligned: at their start, or justified, which always hyphenates"`
		Hyphenation        *bool               `json:"hyphenation,omitempty" doc:"Whether words are hyphenated at the end of lines aligned at their start; justified lines always are"`
		Palette            *reader.Palette     `json:"palette,omitempty" enum:"paper,white,sepia,night,custom" doc:"Colors of the text and the page: a ready pair, or custom, which takes text_color and background_color"`
		TextColor          *string             `json:"text_color,omitempty" pattern:"^#[0-9a-fA-F]{6}$" doc:"Color of the text in the custom palette, an sRGB color in CSS hexadecimal notation, such as #221e19"`
		BackgroundColor    *string             `json:"background_color,omitempty" pattern:"^#[0-9a-fA-F]{6}$" doc:"Color of the page in the custom palette, an sRGB color in CSS hexadecimal notation, such as #f8f2e6"`
		FetchAhead         *int                `json:"fetch_ahead,omitempty" minimum:"0" doc:"How many pages forward the reader fetches beyond the one shown. More than the instance allows answers 422"`
		FetchBehind        *int                `json:"fetch_behind,omitempty" minimum:"0" doc:"How many pages back the reader fetches beyond the one shown. More than the instance allows answers 422"`
		NotePopups         *bool               `json:"note_popups,omitempty" doc:"Whether pointing at a footnote reference shows the note in a popup"`
		LinkPopups         *bool               `json:"link_popups,omitempty" doc:"Whether pointing at a link to another part of the book previews where it leads"`
		ExternalLinkPopups *bool               `json:"external_link_popups,omitempty" doc:"Whether pointing at a link outside the book shows where it leads"`
		AnnouncePages      *bool               `json:"announce_pages,omitempty" doc:"Whether each page turned to is announced to screen readers"`
		HideInterface      *bool               `json:"hide_interface,omitempty" doc:"Whether the reader opens with its interface hidden, showing only the book"`
		Restore            []appreader.Setting `json:"restore,omitempty" enum:"flow,wheel_paging,column_count,font_size,line_height,typeface,line_length,letter_spacing,word_spacing,paragraph_spacing,margin_inline,margin_block,text_align,hyphenation,palette,text_color,background_color,fetch_ahead,fetch_behind,note_popups,link_popups,external_link_popups,announce_pages,hide_interface" doc:"Settings the profile forgets, so they take their default again; a setting cannot be both changed and restored"`
	}
}

func (h *ReaderProfilesHandler) MapEndpoints(api huma.API) {
	profilesGroup := huma.NewGroup(api, "/users/me/reader-profiles")
	profilesGroup.UseSimpleModifier(func(o *huma.Operation) {
		o.Tags = append(o.Tags, "Reader profiles")
	})
	read, write := newReadWriteRouters(profilesGroup, h.uow)
	get(read, "", h.GetProfiles, func(o *huma.Operation) {
		o.Description = "Lists the user's reader profiles by name, each setting with its value in force and whether the profile sets it."
	})
	post(write, "", h.CreateProfile, func(o *huma.Operation) {
		o.DefaultStatus = http.StatusCreated
		o.Description = "Creates a reader profile holding only the settings given; the others take their default. A name the user already gave another profile answers 409."
		o.Errors = append(o.Errors, http.StatusConflict, http.StatusUnprocessableEntity)
	})
	get(read, "/{profile_id}", h.GetProfile)
	patch(write, "/{profile_id}", h.UpdateProfile, func(o *huma.Operation) {
		o.Description = "Changes a reader profile; settings left out stay as they are, and those listed in restore take their default again."
		o.Errors = append(o.Errors, http.StatusConflict, http.StatusUnprocessableEntity)
	})
	del(write, "/{profile_id}", h.DeleteProfile, func(o *huma.Operation) {
		o.DefaultStatus = http.StatusNoContent
	})
}

func (h *ReaderProfilesHandler) GetProfiles(ctx context.Context, request *PageRequest) (*PageResponse[*appreader.ProfileDto], error) {
	viewer, client, err := viewerAndClient(ctx)
	if err != nil {
		return nil, err
	}
	profiles, total, err := appreader.Profiles(ctx, client, viewer.ID, request.page())
	if err != nil {
		return nil, err
	}
	show, err := h.shower(ctx, client, viewer)
	if err != nil {
		return nil, err
	}
	items := make([]*appreader.ProfileDto, len(profiles))
	for i, profile := range profiles {
		items[i] = show(profile)
	}
	return &PageResponse[*appreader.ProfileDto]{Body: PageBody[*appreader.ProfileDto]{TotalCount: total, Items: items}}, nil
}

// shower turns profiles into what the user sees: each setting in force, after
// the user's own settings and the instance's limit.
func (h *ReaderProfilesHandler) shower(ctx context.Context, client *ent.Client, viewer *ent.User) (func(*ent.ReaderProfile) *appreader.ProfileDto, error) {
	limit, err := h.limit(ctx, client)
	if err != nil {
		return nil, err
	}
	account, err := users.Settings(ctx, client, viewer.ID)
	if err != nil {
		return nil, err
	}
	return func(profile *ent.ReaderProfile) *appreader.ProfileDto {
		return appreader.ProfileFromEntity(profile, account, limit)
	}, nil
}

func (h *ReaderProfilesHandler) limit(ctx context.Context, client *ent.Client) (documents.ReaderFetch, error) {
	instance, err := system.Current(ctx, client, h.configured)
	return instance.ReaderFetch, err
}

func (h *ReaderProfilesHandler) CreateProfile(ctx context.Context, request *CreateReaderProfileRequest) (*ReaderProfileResponse, error) {
	viewer, client, err := viewerAndClient(ctx)
	if err != nil {
		return nil, err
	}
	limit, err := h.limit(ctx, client)
	if err != nil {
		return nil, err
	}
	profile, err := appreader.CreateProfile(ctx, client, viewer.ID, appreader.ProfileChanges{
		Name:               &request.Body.Name,
		Flow:               request.Body.Flow,
		WheelPaging:        request.Body.WheelPaging,
		ColumnCount:        request.Body.ColumnCount,
		FontSize:           request.Body.FontSize,
		LineHeight:         request.Body.LineHeight,
		Typeface:           request.Body.Typeface,
		LineLength:         request.Body.LineLength,
		LetterSpacing:      request.Body.LetterSpacing,
		WordSpacing:        request.Body.WordSpacing,
		ParagraphSpacing:   request.Body.ParagraphSpacing,
		MarginInline:       request.Body.MarginInline,
		MarginBlock:        request.Body.MarginBlock,
		TextAlign:          request.Body.TextAlign,
		Hyphenation:        request.Body.Hyphenation,
		Palette:            request.Body.Palette,
		TextColor:          request.Body.TextColor,
		BackgroundColor:    request.Body.BackgroundColor,
		FetchAhead:         request.Body.FetchAhead,
		FetchBehind:        request.Body.FetchBehind,
		NotePopups:         request.Body.NotePopups,
		LinkPopups:         request.Body.LinkPopups,
		ExternalLinkPopups: request.Body.ExternalLinkPopups,
		AnnouncePages:      request.Body.AnnouncePages,
		HideInterface:      request.Body.HideInterface,
	}, limit)
	if err != nil {
		return nil, refusal(err)
	}
	return h.profileResponse(ctx, client, viewer, profile)
}

// refusal answers 422 for changes the reader could not honor.
func refusal(err error) error {
	if errors.Is(err, documents.ErrAboveReaderFetchLimit) || errors.Is(err, appreader.ErrSetAndRestored) {
		return huma.Error422UnprocessableEntity(err.Error())
	}
	return err
}

func (h *ReaderProfilesHandler) profileResponse(ctx context.Context, client *ent.Client, viewer *ent.User, profile *ent.ReaderProfile) (*ReaderProfileResponse, error) {
	show, err := h.shower(ctx, client, viewer)
	if err != nil {
		return nil, err
	}
	return &ReaderProfileResponse{Body: show(profile)}, nil
}

func (h *ReaderProfilesHandler) GetProfile(ctx context.Context, request *GetReaderProfileRequest) (*ReaderProfileResponse, error) {
	viewer, client, err := viewerAndClient(ctx)
	if err != nil {
		return nil, err
	}
	profile, err := appreader.Profile(ctx, client, viewer.ID, request.ProfileId)
	if err != nil {
		return nil, err
	}
	return h.profileResponse(ctx, client, viewer, profile)
}

func (h *ReaderProfilesHandler) UpdateProfile(ctx context.Context, request *UpdateReaderProfileRequest) (*ReaderProfileResponse, error) {
	viewer, client, err := viewerAndClient(ctx)
	if err != nil {
		return nil, err
	}
	profile, err := appreader.Profile(ctx, client, viewer.ID, request.ProfileId)
	if err != nil {
		return nil, err
	}
	limit, err := h.limit(ctx, client)
	if err != nil {
		return nil, err
	}
	updated, err := appreader.UpdateProfile(ctx, profile, appreader.ProfileChanges{
		Name:               request.Body.Name,
		Flow:               request.Body.Flow,
		WheelPaging:        request.Body.WheelPaging,
		ColumnCount:        request.Body.ColumnCount,
		FontSize:           request.Body.FontSize,
		LineHeight:         request.Body.LineHeight,
		Typeface:           request.Body.Typeface,
		LineLength:         request.Body.LineLength,
		LetterSpacing:      request.Body.LetterSpacing,
		WordSpacing:        request.Body.WordSpacing,
		ParagraphSpacing:   request.Body.ParagraphSpacing,
		MarginInline:       request.Body.MarginInline,
		MarginBlock:        request.Body.MarginBlock,
		TextAlign:          request.Body.TextAlign,
		Hyphenation:        request.Body.Hyphenation,
		Palette:            request.Body.Palette,
		TextColor:          request.Body.TextColor,
		BackgroundColor:    request.Body.BackgroundColor,
		FetchAhead:         request.Body.FetchAhead,
		FetchBehind:        request.Body.FetchBehind,
		NotePopups:         request.Body.NotePopups,
		LinkPopups:         request.Body.LinkPopups,
		ExternalLinkPopups: request.Body.ExternalLinkPopups,
		AnnouncePages:      request.Body.AnnouncePages,
		HideInterface:      request.Body.HideInterface,
		Restore:            request.Body.Restore,
	}, limit)
	if err != nil {
		return nil, refusal(err)
	}
	return h.profileResponse(ctx, client, viewer, updated)
}

func (h *ReaderProfilesHandler) DeleteProfile(ctx context.Context, request *GetReaderProfileRequest) (*struct{}, error) {
	viewer, client, err := viewerAndClient(ctx)
	if err != nil {
		return nil, err
	}
	profile, err := appreader.Profile(ctx, client, viewer.ID, request.ProfileId)
	if err != nil {
		return nil, err
	}
	return nil, appreader.DeleteProfile(ctx, client, profile)
}
