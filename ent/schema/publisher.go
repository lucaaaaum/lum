package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// Publisher holds the schema definition for the Publisher entity.
type Publisher struct {
	ent.Schema
}

// Fields of the Publisher.
func (Publisher) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(func() uuid.UUID { return uuid.Must(uuid.NewV7()) }).
			Immutable(),
		field.String("name").NotEmpty().MaxLen(100),
	}
}

// Edges of the Publisher.
func (Publisher) Edges() []ent.Edge {
	return nil
}
