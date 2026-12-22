package shelves

import (
	"time"

	"github.com/google/uuid"

	"lum/ent"
	"lum/internal/domain/sharing"
)

type ShelfDto struct {
	Id            uuid.UUID          `json:"id" doc:"Unique identifier of the shelf (UUIDv7)"`
	Name          string             `json:"name" doc:"Name of the shelf"`
	Description   string             `json:"description,omitempty" doc:"Free-text description of the shelf"`
	Visibility    sharing.Visibility `json:"visibility" enum:"private,public" doc:"Who besides the owner sees the shelf: private (no one) or public (every user who sees the owner's account). The instance's shelves are always public"`
	OwnerId       *uuid.UUID         `json:"owner_id,omitempty" doc:"User who owns the shelf; absent for the instance's shelves, which the administrator keeps"`
	Instance      bool               `json:"instance" doc:"Whether the shelf belongs to the instance rather than to a user"`
	DocumentCount int                `json:"document_count" doc:"How many of the shelf's documents the user making the request sees"`
	CanEdit       bool               `json:"can_edit" doc:"Whether the user making the request may change the shelf and put documents on it"`
	CreatedAt     time.Time          `json:"created_at" doc:"When the shelf was created (RFC 3339, UTC)"`
	UpdatedAt     time.Time          `json:"updated_at" doc:"When the shelf was last changed (RFC 3339, UTC)"`
}

// FromEntity needs no edge loaded. documentCount is how many of its Documents
// the viewer sees, and canEdit whether they may change it, which the shelf
// alone cannot tell.
func FromEntity(s *ent.Shelf, documentCount int, canEdit bool) *ShelfDto {
	return &ShelfDto{
		Id:            s.ID,
		Name:          s.Name,
		Description:   s.Description,
		Visibility:    s.Visibility,
		OwnerId:       s.OwnerID,
		Instance:      s.OwnerID == nil,
		DocumentCount: documentCount,
		CanEdit:       canEdit,
		CreatedAt:     s.CreatedAt,
		UpdatedAt:     s.UpdatedAt,
	}
}
