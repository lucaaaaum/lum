package schema

import (
	"regexp"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// Country holds the schema definition for the Country entity.
// Countries follow ISO 3166-1, and the alpha-2 code is the primary key.
type Country struct {
	ent.Schema
}

// Fields of the Country.
func (Country) Fields() []ent.Field {
	return []ent.Field{
		field.String("id").
			MaxLen(2).
			Match(regexp.MustCompile(`^[A-Z]{2}$`)).
			Immutable(),
		field.String("alpha3").
			MaxLen(3).
			Match(regexp.MustCompile(`^[A-Z]{3}$`)).
			Unique(),
		// English short name from ISO 3166-1, for reference only;
		// localized names and demonyms come from CLDR on the frontend.
		field.String("name").NotEmpty().MaxLen(100),
	}
}

// Edges of the Country.
func (Country) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("nationals", Agent.Type).Ref("nationalities"),
		edge.From("residents", Agent.Type).Ref("residence_countries"),
		edge.To("begun_agents", Agent.Type).
			Annotations(entsql.OnDelete(entsql.SetNull)),
		edge.To("ended_agents", Agent.Type).
			Annotations(entsql.OnDelete(entsql.SetNull)),
		edge.To("origin_works", Work.Type).
			Annotations(entsql.OnDelete(entsql.SetNull)),
		edge.From("publisher_contributions", ManifestationContribution.Type).Ref("publication_countries"),
	}
}
