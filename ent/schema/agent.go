package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// Agent holds the schema definition for the Agent entity.
// An Agent is anyone who can be responsible for a work, expression or
// manifestation (IFLA LRM): an individual person or a collective agent.
type Agent struct {
	ent.Schema
}

// Mixin of the Agent.
func (Agent) Mixin() []ent.Mixin {
	return []ent.Mixin{
		BaseMixin{},
		EDTFDateMixin{
			Name:    "begin_date",
			Comment: "Birth for a person, founding for an organization or jurisdiction, start for a meeting, earliest record for a family.",
		},
		EDTFDateMixin{
			Name:    "end_date",
			Comment: "Death for a person, dissolution for an organization or jurisdiction, end for a meeting, latest record for a family.",
		},
		MatchKeyMixin{Field: "name", MaxLen: 2 * nameMaxLen},
		MatchKeyMixin{Field: "sort_name", MaxLen: 2 * nameMaxLen},
		SortKeyMixin{Preferred: "sort_name", Fallback: "name", MaxLen: 2 * nameMaxLen},
	}
}

// Fields of the Agent.
func (Agent) Fields() []ent.Field {
	return []ent.Field{
		// Agent classes from BIBFRAME (Library of Congress):
		//   - person: an individual.
		//   - family: people related by birth, marriage or adoption.
		//   - organization: a company, institution or other corporate body.
		//   - meeting: a conference, congress or other event credited as author (e.g. proceedings).
		//   - jurisdiction: a government or political entity (e.g. the author of a law).
		field.Enum("kind").
			Values("person", "family", "organization", "meeting", "jurisdiction").
			Default("person"),
		// Preferred name for display, in natural order: "J. R. R. Tolkien" (RDA preferred name).
		field.String("name").NotEmpty().MaxLen(nameMaxLen),
		// Name in sorting order, inverted for persons: "Tolkien, J. R. R."
		// (the form of MARC 100 $a). Falls back to name.
		field.String("sort_name").MaxLen(nameMaxLen).Optional(),
		// Fuller form of a person's name: "John Ronald Reuel Tolkien" (RDA; MARC 100 $q).
		field.String("fuller_name").MaxLen(nameMaxLen).Optional(),
		// Only meaningful for persons. Follows ISO/IEC 5218: male (1) and female (2);
		// not known (0) is left unset, and not applicable (9) is any kind other than person.
		field.Enum("gender").
			Values("male", "female").
			Optional(),
		// A biography for a person, a history for a collective agent.
		field.String("description").MaxLen(4000).Optional(),
		field.String("begin_country_id").MaxLen(2).Optional().Nillable(),
		field.String("end_country_id").MaxLen(2).Optional().Nillable(),
	}
}

// Edges of the Agent.
func (Agent) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("work_contributions", WorkContribution.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("expression_contributions", ExpressionContribution.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("manifestation_contributions", ManifestationContribution.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("variant_names", AgentName.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("outgoing_relations", AgentRelation.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("incoming_relations", AgentRelation.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("identifiers", AgentIdentifier.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("profile", AgentProfile.Type).
			Unique().
			Annotations(entsql.OnDelete(entsql.Cascade)),
		// Citizenship for a person, the country an organization or family is associated with.
		edge.To("nationalities", Country.Type),
		// Places of residence for a person, headquarters for an organization (RDA "place of residence, etc.").
		edge.To("residence_countries", Country.Type),
		edge.From("begin_country", Country.Type).Ref("begun_agents").Field("begin_country_id").Unique(),
		edge.From("end_country", Country.Type).Ref("ended_agents").Field("end_country_id").Unique(),
	}
}
