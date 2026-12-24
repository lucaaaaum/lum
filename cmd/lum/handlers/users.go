package handlers

import (
	"context"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"lum/ent"
	"lum/ent/user"
	"lum/internal/application/system"
	"lum/internal/application/uow"
	"lum/internal/application/users"
	"lum/internal/domain/auth"
	"lum/internal/domain/display"
	"lum/internal/domain/documents"
	"lum/internal/domain/hashing"
	"lum/internal/domain/keyboard"
	"lum/internal/domain/sharing"
)

type UsersHandler struct {
	uow         *uow.Manager
	hashService hashing.HashService
	configured  system.Configured
}

func NewUsersHandler(uow *uow.Manager, hashService hashing.HashService, configured system.Configured) *UsersHandler {
	return &UsersHandler{
		uow:         uow,
		hashService: hashService,
		configured:  configured,
	}
}

type UserResponse struct {
	Body *users.UserDto
}

type CreateUserRequest struct {
	Body AccountBody
}

type GetUserRequest struct {
	UserId uuid.UUID `path:"user_id" doc:"Unique identifier of the user (UUIDv7)"`
}

type SettingsResponse struct {
	Body *users.SettingsDto
}

type UpdateSettingsRequest struct {
	Body struct {
		DefaultDocumentVisibility        *sharing.Visibility  `json:"default_document_visibility,omitempty" enum:"private,public" doc:"Visibility a new document gets when its upload does not choose one"`
		DefaultDocumentDownloadable      *bool                `json:"default_document_downloadable,omitempty" doc:"Whether a new document may be downloaded whole by those who see it; applies only when the instance leaves the choice to owners (the documents.download setting is owner_choice)"`
		DefaultDocumentOthersMayIdentify *bool                `json:"default_document_others_may_identify,omitempty" doc:"Whether the others who see a new document may tell lum which book it is; applies only when the instance leaves the choice to owners (LUM_DOCUMENT_IDENTIFICATION=owner_choice)"`
		ProfileVisibility                *sharing.Visibility  `json:"profile_visibility,omitempty" enum:"private,public" doc:"Whether other users see this account; applies only when the instance lets users choose (the auth.user_visibility setting is user_choice)"`
		DefaultReadingVisibility         *sharing.Visibility  `json:"default_reading_visibility,omitempty" enum:"private,public" doc:"Visibility a new reading gets, which says whether the users who see a document see the user's status, rating and progress on it; applies only when the instance lets users choose (the reading.visibility setting is user_choice)"`
		DefaultAnnotationVisibility      *sharing.Visibility  `json:"default_annotation_visibility,omitempty" enum:"private,public" doc:"Visibility a new highlight gets when its creation does not choose one: private (the user alone) or public (every user who sees the document and the account); applies only when the instance lets users choose (LUM_ANNOTATION_VISIBILITY=user_choice)"`
		DefaultShelfVisibility           *sharing.Visibility  `json:"default_shelf_visibility,omitempty" enum:"private,public" doc:"Visibility a new shelf gets when its creation does not choose one: private (the user alone) or public (every user who sees the account)"`
		ResumeAbandonedReadings          *bool                `json:"resume_abandoned_readings,omitempty" doc:"Whether opening a document the user abandoned marks it as being read again"`
		NewCollectionsOfBook             *bool                `json:"new_collections_of_book,omitempty" doc:"Whether a highlight group created while reading belongs to that document alone unless the user says otherwise"`
		ReaderFetchAhead                 *int                 `json:"reader_fetch_ahead,omitempty" minimum:"0" doc:"How many pages forward the reader fetches beyond the one shown, a page being a screen when scrolling; the reader never fetches more than the instance allows, and the choice is kept as made when the instance lowers its limit"`
		ReaderFetchBehind                *int                 `json:"reader_fetch_behind,omitempty" minimum:"0" doc:"How many pages back the reader fetches beyond the one shown, a page being a screen when scrolling; the reader never fetches more than the instance allows, and the choice is kept as made when the instance lowers its limit"`
		SingleKeyShortcuts               *bool                `json:"single_key_shortcuts,omitempty" doc:"Whether keyboard shortcuts of a single character (a letter, a digit or a punctuation mark, with no modifier) work; turning them off leaves only those the user gave a modifier, such as Alt+t (WCAG 2.1.4)"`
		ShortcutKeys                     *keyboard.Keys       `json:"shortcut_keys,omitempty" doc:"The keys the user chose for the interface's actions, by action (lowercase letters and underscores), each 1 to 40 characters with no control character, at most 100; replaces every key chosen before, and an empty object brings every action back to the interface's default"`
		Motion                           *display.Motion      `json:"motion,omitempty" enum:"system,reduce,full" doc:"How much the interface moves (page turns, transitions, animated decorations): system follows the device's reduced motion setting, reduce keeps changes instant or short fades, full animates"`
		Theme                            *display.Theme       `json:"theme,omitempty" enum:"paper,desk,cabinet,plain" doc:"The look of the interface, which never changes its layout: paper (the default) is paper on one scale of elevation with glass on the floating bars, desk is a card-catalog desk with felt, folder tabs and catalog cards, cabinet is a reading cabinet with a bookcase of oak by day and walnut at night, stitched leather and paper labels, plain is the flat look lum had before its themes"`
		ColorScheme                      *display.ColorScheme `json:"color_scheme,omitempty" enum:"system,light,dark" doc:"Whether the interface is drawn light or dark: system (the default) follows the device's setting, light and dark fix it whatever the device says"`
		BookView                         *display.BookView    `json:"book_view,omitempty" enum:"front,above,above_turned,side,side_perspective" doc:"The angle the books on a shelf are seen from: front (the default) shows the cover alone, above looks down on the top of the pages, above_turned looks down on a book turned a little, showing the top and the side of its pages, side shows the side of the pages with the cover level, side_perspective is side with perspective"`
		InterfaceLanguage                *string              `json:"interface_language,omitempty" maxLength:"35" doc:"The language the interface speaks to the user, as a BCP 47 tag such as pt-BR, saved in canonical form; an empty string leaves it to each device again"`
	}
}

func (h *UsersHandler) MapEndpoints(api huma.API) {
	usersGroup := huma.NewGroup(api, "/users")
	usersGroup.UseSimpleModifier(func(o *huma.Operation) {
		o.Tags = append(o.Tags, "Users")
	})
	read, write := newReadWriteRouters(usersGroup, h.uow)
	get(read, "", h.GetUsers, func(o *huma.Operation) {
		o.Description = "Lists the accounts the user may see: their own, every one for the administrator, and the others as the auth.user_visibility setting says."
	})
	post(write, "", h.CreateUser, adminOnly, func(o *huma.Operation) {
		o.DefaultStatus = http.StatusCreated
		o.Description = "Creates a member account. Only the administrator may, whether or not registration is open."
		o.Errors = append(o.Errors, http.StatusConflict)
	})
	get(read, "/me", h.GetMe)
	get(read, "/me/settings", h.GetMySettings)
	patch(write, "/me/settings", h.UpdateMySettings)
	get(read, "/{user_id}", h.GetUser)
}

func (h *UsersHandler) GetUsers(ctx context.Context, request *PageRequest) (*PageResponse[*users.UserDto], error) {
	viewer, err := currentUser(ctx)
	if err != nil {
		return nil, err
	}
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	settings, err := system.Current(ctx, client, h.configured)
	if err != nil {
		return nil, err
	}
	query := client.User.Query().Where(users.VisibleTo(viewer, settings.UserVisibility))
	totalCount, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}

	entities, err := query.
		Order(user.ByID()).
		Offset(request.Offset).
		Limit(request.Limit).
		All(ctx)
	if err != nil {
		return nil, err
	}

	items := make([]*users.UserDto, len(entities))
	for i, entity := range entities {
		items[i] = users.FromEntity(entity)
	}
	return &PageResponse[*users.UserDto]{
		Body: PageBody[*users.UserDto]{
			TotalCount: totalCount,
			Items:      items,
		},
	}, nil
}

func (h *UsersHandler) CreateUser(ctx context.Context, request *CreateUserRequest) (*UserResponse, error) {
	viewer, err := currentUser(ctx)
	if err != nil {
		return nil, err
	}
	if err := requireAdmin(viewer); err != nil {
		return nil, err
	}

	account, err := newAccount(h.hashService, request.Body)
	if err != nil {
		return nil, err
	}
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}
	created, err := users.CreateAccount(ctx, client, account, auth.RoleMember)
	if err != nil {
		return nil, accountError(err)
	}
	return &UserResponse{Body: users.FromEntity(created)}, nil
}

func (h *UsersHandler) GetMe(ctx context.Context, _ *struct{}) (*UserResponse, error) {
	viewer, err := currentUser(ctx)
	if err != nil {
		return nil, err
	}
	return &UserResponse{Body: users.FromEntity(viewer)}, nil
}

func (h *UsersHandler) GetMySettings(ctx context.Context, _ *struct{}) (*SettingsResponse, error) {
	viewer, err := currentUser(ctx)
	if err != nil {
		return nil, err
	}
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}
	settings, err := users.Settings(ctx, client, viewer.ID)
	if err != nil {
		return nil, err
	}
	return h.settingsResponse(ctx, client, settings)
}

func (h *UsersHandler) settingsResponse(ctx context.Context, client *ent.Client, settings *ent.UserSettings) (*SettingsResponse, error) {
	instance, err := system.Current(ctx, client, h.configured)
	if err != nil {
		return nil, err
	}
	return &SettingsResponse{Body: users.SettingsFromEntity(settings, instance.ReaderFetch)}, nil
}

func (h *UsersHandler) UpdateMySettings(ctx context.Context, request *UpdateSettingsRequest) (*SettingsResponse, error) {
	viewer, err := currentUser(ctx)
	if err != nil {
		return nil, err
	}
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}
	instance, err := system.Current(ctx, client, h.configured)
	if err != nil {
		return nil, err
	}
	interfaceLanguage, err := canonicalLanguageChoice(request.Body.InterfaceLanguage)
	if err != nil {
		return nil, err
	}
	settings, err := users.UpdateSettings(ctx, client, viewer.ID, users.SettingsChanges{
		DefaultDocumentVisibility:        request.Body.DefaultDocumentVisibility,
		DefaultDocumentDownloadable:      request.Body.DefaultDocumentDownloadable,
		DefaultDocumentOthersMayIdentify: request.Body.DefaultDocumentOthersMayIdentify,
		ProfileVisibility:                request.Body.ProfileVisibility,
		DefaultReadingVisibility:         request.Body.DefaultReadingVisibility,
		DefaultAnnotationVisibility:      request.Body.DefaultAnnotationVisibility,
		DefaultShelfVisibility:           request.Body.DefaultShelfVisibility,
		ResumeAbandonedReadings:          request.Body.ResumeAbandonedReadings,
		NewCollectionsOfBook:             request.Body.NewCollectionsOfBook,
		ReaderFetchAhead:                 request.Body.ReaderFetchAhead,
		ReaderFetchBehind:                request.Body.ReaderFetchBehind,
		SingleKeyShortcuts:               request.Body.SingleKeyShortcuts,
		ShortcutKeys:                     request.Body.ShortcutKeys,
		Motion:                           request.Body.Motion,
		Theme:                            request.Body.Theme,
		ColorScheme:                      request.Body.ColorScheme,
		BookView:                         request.Body.BookView,
		InterfaceLanguage:                interfaceLanguage,
	}, instance.ReaderFetch)
	if errors.Is(err, documents.ErrAboveReaderFetchLimit) || errors.Is(err, keyboard.ErrInvalidKeys) {
		return nil, huma.Error422UnprocessableEntity(err.Error())
	}
	if err != nil {
		return nil, err
	}
	return &SettingsResponse{Body: users.SettingsFromEntity(settings, instance.ReaderFetch)}, nil
}

func canonicalLanguageChoice(value *string) (*string, error) {
	if value == nil {
		return nil, nil
	}
	canonical, err := canonicalLanguage(*value)
	if err != nil {
		return nil, err
	}
	return &canonical, nil
}

// An account the user may not see answers 404, as if it did not exist (RFC
// 9110, section 15.5.5).
func (h *UsersHandler) GetUser(ctx context.Context, request *GetUserRequest) (*UserResponse, error) {
	viewer, err := currentUser(ctx)
	if err != nil {
		return nil, err
	}
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}
	settings, err := system.Current(ctx, client, h.configured)
	if err != nil {
		return nil, err
	}
	found, err := client.User.Query().
		Where(user.ID(request.UserId), users.VisibleTo(viewer, settings.UserVisibility)).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, huma.Error404NotFound("User not found")
	}
	if err != nil {
		return nil, err
	}
	return &UserResponse{Body: users.FromEntity(found)}, nil
}
