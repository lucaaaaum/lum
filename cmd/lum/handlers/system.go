package handlers

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"lum/internal/application/system"
	"lum/internal/application/uow"
	"lum/internal/domain/documents"
)

type SystemHandler struct {
	uow        *uow.Manager
	configured system.Configured
	// enqueueArrangement schedules the arrangement of the whole library, so
	// stored files follow a changed layout or template.
	enqueueArrangement func(context.Context, documents.LibrarySettings) error
}

func NewSystemHandler(uow *uow.Manager, configured system.Configured, enqueueArrangement func(context.Context, documents.LibrarySettings) error) *SystemHandler {
	return &SystemHandler{uow: uow, configured: configured, enqueueArrangement: enqueueArrangement}
}

type SystemSettingsResponse struct {
	Body *system.SystemSettingsDto
}

type PublicSystemSettingsResponse struct {
	Body *system.PublicSystemSettingsDto
}

type UpdateSystemSettingsRequest struct {
	Body system.SystemSettingsChangesDto
}

func (h *SystemHandler) MapEndpoints(api huma.API) {
	systemGroup := huma.NewGroup(api, "/system")
	systemGroup.UseSimpleModifier(func(o *huma.Operation) {
		o.Tags = append(o.Tags, "System")
	})
	read, write := newReadWriteRouters(systemGroup, h.uow)
	get(read, "/settings", h.GetSettings, adminOnly, func(o *huma.Operation) {
		o.Description = "Shows the instance settings in force, grouped as in the configuration file, each with whether the configuration file or the environment locks it."
	})
	get(read, "/settings/public", h.GetPublicSettings, func(o *huma.Operation) {
		o.Description = "Shows the instance settings in force that every signed-in user may see, grouped as in /system/settings, so a client offers a choice only where the instance leaves it to the user."
	})
	patch(write, "/settings", h.UpdateSettings, adminOnly, func(o *huma.Operation) {
		o.Description = "Changes instance settings; those left out stay as they are. Changing a setting the configuration file or the environment sets answers 409, and nothing is changed. A new library layout or template moves the stored files in the background."
		o.Errors = append(o.Errors, http.StatusConflict, http.StatusUnprocessableEntity)
	})
}

func (h *SystemHandler) GetSettings(ctx context.Context, _ *struct{}) (*SystemSettingsResponse, error) {
	viewer, err := currentUser(ctx)
	if err != nil {
		return nil, err
	}
	if err := requireAdmin(viewer); err != nil {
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
	return &SystemSettingsResponse{Body: system.FromSettings(settings, h.configured)}, nil
}

func (h *SystemHandler) GetPublicSettings(ctx context.Context, _ *struct{}) (*PublicSystemSettingsResponse, error) {
	if _, err := currentUser(ctx); err != nil {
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
	return &PublicSystemSettingsResponse{Body: system.PublicFromSettings(settings)}, nil
}

func (h *SystemHandler) UpdateSettings(ctx context.Context, request *UpdateSystemSettingsRequest) (*SystemSettingsResponse, error) {
	viewer, err := currentUser(ctx)
	if err != nil {
		return nil, err
	}
	if err := requireAdmin(viewer); err != nil {
		return nil, err
	}
	changes, err := settingsChanges(request.Body)
	if err != nil {
		return nil, err
	}
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	before, err := system.Current(ctx, client, h.configured)
	if err != nil {
		return nil, err
	}
	after, err := system.Update(ctx, client, h.configured, changes)
	var locked *system.LockedError
	if errors.As(err, &locked) {
		return nil, huma.Error409Conflict(locked.Error())
	}
	if errors.Is(err, system.ErrUnknownMetadataSource) {
		return nil, huma.Error422UnprocessableEntity(err.Error())
	}
	if err != nil {
		return nil, err
	}
	if placesFilesElsewhere(before.Library, after.Library) {
		if err := h.enqueueArrangement(ctx, after.Library); err != nil {
			return nil, err
		}
	}
	return &SystemSettingsResponse{Body: system.FromSettings(after, h.configured)}, nil
}

func settingsChanges(body system.SystemSettingsChangesDto) (system.Changes, error) {
	var changes system.Changes
	if body.Instance != nil && body.Instance.Name != nil {
		name := strings.TrimSpace(*body.Instance.Name)
		changes.InstanceName = &name
	}
	if body.Auth != nil {
		changes.Registration = body.Auth.Registration
		changes.UserVisibility = body.Auth.UserVisibility
	}
	if body.Documents != nil {
		changes.DocumentDownload = body.Documents.Download
		changes.DocumentIdentification = body.Documents.Identification
	}
	if body.Reading != nil {
		changes.ReadingVisibility = body.Reading.Visibility
	}
	if body.Annotations != nil {
		changes.AnnotationVisibility = body.Annotations.Visibility
	}
	if body.Library != nil {
		changes.LibraryLayout = body.Library.Layout
		if body.Library.Template != nil {
			template, err := documents.ParsePathTemplate(*body.Library.Template)
			if err != nil {
				return system.Changes{}, huma.Error422UnprocessableEntity("Invalid library template", err)
			}
			changes.LibraryTemplate = &template
		}
	}
	if body.Metadata != nil {
		changes.MetadataSources = body.Metadata.Sources
		changes.AgentSources = body.Metadata.AgentSources
	}
	if body.Reader != nil {
		changes.ReaderFetchAhead = body.Reader.FetchAhead
		changes.ReaderFetchBehind = body.Reader.FetchBehind
	}
	return changes, nil
}

func placesFilesElsewhere(before, after documents.LibrarySettings) bool {
	return before.Layout != after.Layout || before.Template.String() != after.Template.String()
}
