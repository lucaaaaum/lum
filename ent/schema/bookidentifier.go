package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// BookIdentifier holds the schema definition for the BookIdentifier entity.
type BookIdentifier struct {
	ent.Schema
}

// Fields of the BookIdentifier.
func (BookIdentifier) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(func() uuid.UUID { return uuid.Must(uuid.NewV7()) }).
			Immutable(),
		field.String("provider").NotEmpty().MaxLen(100),
		field.String("identifier").NotEmpty().MaxLen(500),
	}
}

// Edges of the BookIdentifier.
func (BookIdentifier) Edges() []ent.Edge {
	return nil
}
