package schema

import (
	"context"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"entgo.io/ent/schema/mixin"

	"lum/internal/domain/catalog"
)

// MatchKeyMixin adds an indexed "<Field>_key" column holding
// catalog.MatchKey of the text field Field, which a hook keeps in sync. It
// lets cataloging find a name or title however a file spells it, with an
// equality lookup. Never set the key column directly.
type MatchKeyMixin struct {
	mixin.Schema
	Field string
	// MaxLen bounds the key; folding can lengthen text ("ß" becomes "ss"),
	// so it is larger than the field's own.
	MaxLen int
}

func (m MatchKeyMixin) keyName() string {
	return m.Field + "_key"
}

// Fields of the MatchKeyMixin.
func (m MatchKeyMixin) Fields() []ent.Field {
	return []ent.Field{
		field.String(m.keyName()).
			MaxLen(m.MaxLen).
			Optional().
			Comment("Derived from " + m.Field + " by a hook; see catalog.MatchKey."),
	}
}

// Indexes of the MatchKeyMixin.
func (m MatchKeyMixin) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields(m.keyName()),
	}
}

// Hooks of the MatchKeyMixin.
func (m MatchKeyMixin) Hooks() []ent.Hook {
	return []ent.Hook{
		func(next ent.Mutator) ent.Mutator {
			return ent.MutateFunc(func(ctx context.Context, mut ent.Mutation) (ent.Value, error) {
				if v, ok := mut.Field(m.Field); ok {
					if err := mut.SetField(m.keyName(), catalog.MatchKey(v.(string))); err != nil {
						return nil, err
					}
				} else if mut.FieldCleared(m.Field) {
					if err := mut.ClearField(m.keyName()); err != nil {
						return nil, err
					}
				}
				return next.Mutate(ctx, mut)
			})
		},
	}
}
