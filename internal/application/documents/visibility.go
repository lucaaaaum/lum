package documents

import (
	"github.com/google/uuid"

	"lum/ent/document"
	"lum/ent/predicate"
	"lum/internal/domain/sharing"
)

// VisibleTo restricts a query to the Documents viewer may see: their own, and
// the public ones of other users. The administrator gets no exception, and a
// Document without an owner is seen by no one.
func VisibleTo(viewerId uuid.UUID) predicate.Document {
	return document.Or(
		document.OwnerID(viewerId),
		document.And(
			document.VisibilityEQ(sharing.Public),
			document.OwnerIDNotNil(),
		),
	)
}
