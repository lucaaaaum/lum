package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// ManifestationContribution holds the schema definition for the ManifestationContribution entity.
// It links an Agent to a Manifestation they contributed to, along with the role they played.
type ManifestationContribution struct {
	ent.Schema
}

// Mixin of the ManifestationContribution.
func (ManifestationContribution) Mixin() []ent.Mixin {
	return []ent.Mixin{BaseMixin{}}
}

// Fields of the ManifestationContribution.
func (ManifestationContribution) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("agent_id", uuid.UUID{}),
		field.UUID("manifestation_id", uuid.UUID{}),
		// Roles follow the MARC Code List for Relators (Library of Congress).
		// The MARC code is noted beside each value.
		field.Enum("role").Values(
			"publisher",                               // pbl
			"editor_of_compilation",                   // edc
			"compiler",                                // com
			"writer_of_introduction",                  // win
			"writer_of_preface",                       // wpr
			"author_of_afterword",                     // aft
			"writer_of_supplementary_textual_content", // wst
			"illustrator",                             // ill
			"cover_designer",                          // cov
			"book_designer",                           // bkd
			"proofreader",                             // pfr
			"contributor",                             // ctb
			"other",                                   // oth
		),
		// Free-text detail about the role, e.g. the actual role when it is "other".
		field.String("role_description").MaxLen(200).Default(""),
		// The name as printed in the resource, when it differs from the agent's
		// name: "J.R.R. Tolkien", "Bachman" (RDA statement of responsibility).
		field.String("credited_as").MaxLen(nameMaxLen).Optional(),
		// Order of this credit among the others: 1 for the first author, and so
		// on (ONIX SequenceNumber).
		field.Int("position").Positive().Optional(),
	}
}

// Edges of the ManifestationContribution.
func (ManifestationContribution) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("agent", Agent.Type).
			Ref("manifestation_contributions").
			Field("agent_id").
			Unique().
			Required(),
		edge.From("manifestation", Manifestation.Type).
			Ref("contributions").
			Field("manifestation_id").
			Unique().
			Required(),
		// Places of publication declared for this publisher on the title page
		// ("Oxford; New York: Oxford University Press"). Only meaningful for the
		// publisher role.
		edge.To("publication_countries", Country.Type),
	}
}

// Indexes of the ManifestationContribution.
func (ManifestationContribution) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("agent_id", "manifestation_id", "role", "role_description").Unique(),
	}
}
