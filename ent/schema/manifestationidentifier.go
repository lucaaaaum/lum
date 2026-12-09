package schema

import (
	"context"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"

	gen "lum/ent"
	"lum/ent/hook"
	"lum/ent/manifestationidentifier"
	"lum/internal/domain/identifiers"
)

// ManifestationIdentifier holds the schema definition for the ManifestationIdentifier entity.
type ManifestationIdentifier struct {
	ent.Schema
}

// Mixin of the ManifestationIdentifier.
func (ManifestationIdentifier) Mixin() []ent.Mixin {
	return []ent.Mixin{BaseMixin{}}
}

// Fields of the ManifestationIdentifier.
func (ManifestationIdentifier) Fields() []ent.Field {
	return []ent.Field{
		// The identifier scheme. Standard schemes first, then provider-specific ones.
		// Scheme and value are immutable: fixing a typo means replacing the identifier,
		// which keeps normalization in Hooks to the create operation.
		field.Enum("scheme").Values(
			"isbn",         // ISO 2108; stored as ISBN-13 digits, ISBN-10 is converted
			"issn",         // ISO 3297; stored as NNNN-NNNC
			"doi",          // ISO 26324
			"lccn",         // Library of Congress Control Number
			"oclc",         // OCLC / WorldCat number
			"asin",         // Amazon Standard Identification Number
			"google_books", // Google Books volume ID
			"open_library", // Open Library edition ID (OL…M)
			"goodreads",    // Goodreads book ID
		).Immutable(),
		field.UUID("manifestation_id", uuid.UUID{}),
		field.String("identifier").NotEmpty().MaxLen(500).Immutable(),
	}
}

// Edges of the ManifestationIdentifier.
func (ManifestationIdentifier) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("manifestation", Manifestation.Type).
			Ref("identifiers").
			Field("manifestation_id").
			Unique().
			Required(),
	}
}

// Indexes of the ManifestationIdentifier.
func (ManifestationIdentifier) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("scheme", "identifier").Unique(),
	}
}

// Hooks of the ManifestationIdentifier.
func (ManifestationIdentifier) Hooks() []ent.Hook {
	return []ent.Hook{
		// Normalize standard identifiers before saving, so the unique index
		// catches "978-85-359-0277-1" and "8535902775" as the same ISBN.
		hook.On(func(next ent.Mutator) ent.Mutator {
			return hook.ManifestationIdentifierFunc(func(ctx context.Context, m *gen.ManifestationIdentifierMutation) (gen.Value, error) {
				scheme, ok := m.Scheme()
				value, ok2 := m.Identifier()
				if !ok || !ok2 {
					return next.Mutate(ctx, m)
				}
				var normalize func(string) (string, error)
				switch scheme {
				case manifestationidentifier.SchemeIsbn:
					normalize = identifiers.NormalizeISBN
				case manifestationidentifier.SchemeIssn:
					normalize = identifiers.NormalizeISSN
				default:
					return next.Mutate(ctx, m)
				}
				normalized, err := normalize(value)
				if err != nil {
					return nil, err
				}
				m.SetIdentifier(normalized)
				return next.Mutate(ctx, m)
			})
		}, ent.OpCreate),
	}
}
