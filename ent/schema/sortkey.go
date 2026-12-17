package schema

import (
	"context"
	"fmt"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"entgo.io/ent/schema/mixin"

	"lum/internal/domain/catalog"
)

// sortKeyColumn is the column SortKeyMixin adds.
const sortKeyColumn = "sort_key"

// SortKeyMixin adds an indexed "sort_key" column holding catalog.MatchKey of
// the Preferred field (sort_title, sort_name), or of the Fallback field
// (title, name) when it is empty, which a hook keeps in sync. Listings sort on
// it, so "Água viva" sorts beside "Alienista, O" instead of after "Z", as
// byte order would put it. Never set the column directly.
type SortKeyMixin struct {
	mixin.Schema
	Preferred string
	Fallback  string
	// MaxLen bounds the key; folding can lengthen text ("ß" becomes "ss").
	MaxLen int
}

// Fields of the SortKeyMixin.
func (m SortKeyMixin) Fields() []ent.Field {
	return []ent.Field{
		field.String(sortKeyColumn).
			MaxLen(m.MaxLen).
			Optional().
			Comment("Derived from " + m.Preferred + ", or " + m.Fallback + ", by a hook; see catalog.MatchKey."),
	}
}

// Indexes of the SortKeyMixin.
func (m SortKeyMixin) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields(sortKeyColumn),
	}
}

// Hooks of the SortKeyMixin.
func (m SortKeyMixin) Hooks() []ent.Hook {
	return []ent.Hook{
		func(next ent.Mutator) ent.Mutator {
			return ent.MutateFunc(func(ctx context.Context, mut ent.Mutation) (ent.Value, error) {
				if !m.touches(mut) {
					return next.Mutate(ctx, mut)
				}
				preferred, err := m.value(ctx, mut, m.Preferred)
				if err != nil {
					return nil, err
				}
				fallback, err := m.value(ctx, mut, m.Fallback)
				if err != nil {
					return nil, err
				}
				key := catalog.MatchKey(preferred)
				if key == "" {
					key = catalog.MatchKey(fallback)
				}
				if err := mut.SetField(sortKeyColumn, key); err != nil {
					return nil, err
				}
				return next.Mutate(ctx, mut)
			})
		},
	}
}

func (m SortKeyMixin) touches(mut ent.Mutation) bool {
	for _, name := range []string{m.Preferred, m.Fallback} {
		if _, ok := mut.Field(name); ok || mut.FieldCleared(name) {
			return true
		}
	}
	return false
}

// value is the field as it will be saved: the mutation's value, or the
// stored one when the mutation leaves it alone. A bulk update cannot read the
// stored value of each row, so it must not change one field without the other.
func (m SortKeyMixin) value(ctx context.Context, mut ent.Mutation, name string) (string, error) {
	if v, ok := mut.Field(name); ok {
		return v.(string), nil
	}
	switch {
	case mut.FieldCleared(name), mut.Op().Is(ent.OpCreate):
		return "", nil
	case mut.Op().Is(ent.OpUpdateOne):
		old, err := mut.OldField(ctx, name)
		if err != nil {
			return "", err
		}
		return old.(string), nil
	default:
		return "", fmt.Errorf("%s and %s must be updated together in a bulk update, to keep %s in sync", m.Preferred, m.Fallback, sortKeyColumn)
	}
}
