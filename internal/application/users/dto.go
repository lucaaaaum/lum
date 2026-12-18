package users

import (
	"github.com/google/uuid"

	"lum/ent"
	"lum/internal/domain/auth"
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
	DefaultDocumentVisibility   sharing.Visibility `json:"default_document_visibility" enum:"private,public" doc:"Visibility a new document gets when its upload does not choose one"`
	DefaultDocumentDownloadable bool               `json:"default_document_downloadable" doc:"Whether a new document may be downloaded whole by those who see it; applies only when the instance leaves the choice to owners (LUM_DOCUMENT_DOWNLOAD=owner_choice)"`
	ProfileVisibility           sharing.Visibility `json:"profile_visibility" enum:"private,public" doc:"Whether other users see this account; applies only when the instance lets users choose (LUM_USER_VISIBILITY=user_choice)"`
}

func SettingsFromEntity(s *ent.UserSettings) *SettingsDto {
	return &SettingsDto{
		DefaultDocumentVisibility:   s.DefaultDocumentVisibility,
		DefaultDocumentDownloadable: s.DefaultDocumentDownloadable,
		ProfileVisibility:           s.ProfileVisibility,
	}
}
