package users

import (
	"github.com/google/uuid"

	"lum/ent"
)

type UserDto struct {
	Id       uuid.UUID `json:"id" doc:"Unique identifier of the user (UUIDv7)"`
	Username string    `json:"username" doc:"Login name, normalized to lowercase (PRECIS UsernameCaseMapped, RFC 8265)"`
	Name     string    `json:"name,omitempty" doc:"Real name of the person, in natural order"`
	Bio      string    `json:"bio,omitempty" doc:"Short biography written by the user"`
}

func FromEntity(u *ent.User) *UserDto {
	return &UserDto{
		Id:       u.ID,
		Username: u.Username,
		Name:     u.Name,
		Bio:      u.Bio,
	}
}
