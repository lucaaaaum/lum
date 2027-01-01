package personaltokens

import (
	"time"

	"github.com/google/uuid"

	"lum/ent"
)

type PersonalTokenDto struct {
	Id         uuid.UUID  `json:"id" doc:"Unique identifier of the token (UUIDv7); never the token itself"`
	Label      string     `json:"label" doc:"Name its user gave the token, such as the program that uses it"`
	CreatedAt  time.Time  `json:"created_at" doc:"When the token was created (RFC 3339, UTC)"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty" doc:"When the token stops working (RFC 3339, UTC); absent when it never expires"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty" doc:"When a program last used the token, to within an hour (RFC 3339, UTC); absent when none did"`
}

func FromEntity(t *ent.PersonalToken) *PersonalTokenDto {
	return &PersonalTokenDto{
		Id:         t.ID,
		Label:      t.Label,
		CreatedAt:  t.CreatedAt,
		ExpiresAt:  t.ExpiresAt,
		LastUsedAt: t.LastUsedAt,
	}
}
