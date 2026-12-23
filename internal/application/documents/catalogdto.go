package documents

import (
	"slices"
	"time"

	"github.com/google/uuid"

	"lum/ent"
	"lum/internal/domain/catalog"
	documentsdomain "lum/internal/domain/documents"
	"lum/internal/domain/identifiers"
)

// The constructors below read edges that must be loaded beforehand: the
// queries in catalogqueries.go load exactly what each DTO needs.

type AgentSummaryDto struct {
	Id   uuid.UUID `json:"id" doc:"Unique identifier of the agent (UUIDv7)"`
	Name string    `json:"name" doc:"Preferred name, in natural order (RDA)"`
	Kind string    `json:"kind" enum:"person,family,organization,meeting,jurisdiction" doc:"Agent class (BIBFRAME)"`
}

func agentSummary(a *ent.Agent) AgentSummaryDto {
	return AgentSummaryDto{Id: a.ID, Name: a.Name, Kind: a.Kind.String()}
}

// Credit is what every contribution holds besides its role.
type Credit struct {
	Agent           AgentSummaryDto `json:"agent" doc:"Who contributed"`
	RoleDescription string          `json:"role_description,omitempty" doc:"Free-text detail about the role"`
	RelatorCode     string          `json:"relator_code,omitempty" doc:"MARC relator code the source declared when it is not one of this level's roles, which then reads contributor"`
	CreditedAs      string          `json:"credited_as,omitempty" doc:"The name as printed, when it differs from the agent's (RDA statement of responsibility)"`
	Position        int             `json:"position,omitempty" doc:"Order of the credit among the others, from 1 (ONIX SequenceNumber)"`
}

func creditDto(agent *ent.Agent, roleDescription, relatorCode, creditedAs string, position int) Credit {
	return Credit{
		Agent:           agentSummary(agent),
		RoleDescription: roleDescription,
		RelatorCode:     relatorCode,
		CreditedAs:      creditedAs,
		Position:        position,
	}
}

type WorkContributionDto struct {
	Role catalog.WorkRole `json:"role" enum:"author,adapter,illustrator,artist,colorist,photographer,cartographer,interviewer,interviewee,contributor,other" doc:"Role in creating the work, a MARC relator term in snake_case"`
	Credit
}

type ExpressionContributionDto struct {
	Role catalog.ExpressionRole `json:"role" enum:"translator,editor,abridger,annotator,commentator_for_written_text,narrator,contributor,other" doc:"Role in realizing the text, a MARC relator term in snake_case"`
	Credit
}

type ManifestationContributionDto struct {
	Role catalog.ManifestationRole `json:"role" enum:"publisher,editor_of_compilation,compiler,writer_of_introduction,writer_of_preface,author_of_afterword,writer_of_supplementary_textual_content,illustrator,cover_designer,book_designer,proofreader,contributor,other" doc:"Role in producing the edition, a MARC relator term in snake_case"`
	Credit
}

func workContributions(contributions []*ent.WorkContribution) []WorkContributionDto {
	dtos := make([]WorkContributionDto, len(contributions))
	for i, c := range contributions {
		dtos[i] = WorkContributionDto{Role: c.Role, Credit: creditDto(c.Edges.Agent, c.RoleDescription, c.RelatorCode, c.CreditedAs, c.Position)}
	}
	return dtos
}

func expressionContributions(contributions []*ent.ExpressionContribution) []ExpressionContributionDto {
	dtos := make([]ExpressionContributionDto, len(contributions))
	for i, c := range contributions {
		dtos[i] = ExpressionContributionDto{Role: c.Role, Credit: creditDto(c.Edges.Agent, c.RoleDescription, c.RelatorCode, c.CreditedAs, c.Position)}
	}
	return dtos
}

func manifestationContributions(contributions []*ent.ManifestationContribution) []ManifestationContributionDto {
	dtos := make([]ManifestationContributionDto, len(contributions))
	for i, c := range contributions {
		dtos[i] = ManifestationContributionDto{Role: c.Role, Credit: creditDto(c.Edges.Agent, c.RoleDescription, c.RelatorCode, c.CreditedAs, c.Position)}
	}
	return dtos
}

type WorkSummaryDto struct {
	Id      uuid.UUID         `json:"id" doc:"Unique identifier of the work (UUIDv7)"`
	Title   string            `json:"title" doc:"Preferred title of the work (RDA; MARC 130/240)"`
	Authors []AgentSummaryDto `json:"authors" doc:"Authors of the work, in credit order"`
}

// WorkSummaryFromEntity needs the work's author contributions loaded, with
// their agents.
func WorkSummaryFromEntity(w *ent.Work) WorkSummaryDto {
	return WorkSummaryDto{Id: w.ID, Title: w.Title, Authors: authors(w)}
}

func authors(w *ent.Work) []AgentSummaryDto {
	summaries := []AgentSummaryDto{}
	for _, c := range w.Edges.Contributions {
		if c.Role == catalog.WorkRoleAuthor {
			summaries = append(summaries, agentSummary(c.Edges.Agent))
		}
	}
	return summaries
}

type ExpressionSummaryDto struct {
	Id       uuid.UUID      `json:"id" doc:"Unique identifier of the expression (UUIDv7)"`
	Title    string         `json:"title,omitempty" doc:"Title of the expression when it differs from the work's, such as a translated title"`
	Language string         `json:"language" doc:"Language of the text (BCP 47); und when undetermined"`
	Work     WorkSummaryDto `json:"work" doc:"Work the expression realizes"`
}

func expressionSummary(e *ent.Expression) ExpressionSummaryDto {
	return ExpressionSummaryDto{Id: e.ID, Title: e.Title, Language: e.Language, Work: WorkSummaryFromEntity(e.Edges.Work)}
}

type ManifestationSummaryDto struct {
	Id              uuid.UUID         `json:"id" doc:"Unique identifier of the manifestation (UUIDv7)"`
	Title           string            `json:"title" doc:"Title proper (RDA; MARC 245 $a)"`
	Subtitle        string            `json:"subtitle,omitempty" doc:"Other title information (MARC 245 $b)"`
	PublicationDate string            `json:"publication_date,omitempty" doc:"Date of publication (EDTF, ISO 8601-2)"`
	Authors         []AgentSummaryDto `json:"authors" doc:"Authors of the works the edition embodies, in credit order"`
	Accessibility   *AccessibilityDto `json:"accessibility,omitempty" doc:"How the edition can be read, as its file says (EPUB Accessibility 1.1); absent when it says nothing"`
}

// ManifestationSummaryFromEntity needs the manifestation's expressions loaded,
// each with its work and the work's author contributions.
func ManifestationSummaryFromEntity(m *ent.Manifestation) *ManifestationSummaryDto {
	summary := &ManifestationSummaryDto{
		Id:              m.ID,
		Title:           m.Title,
		Subtitle:        m.Subtitle,
		PublicationDate: m.PublicationDate,
		Authors:         []AgentSummaryDto{},
		Accessibility:   accessibilityDto(m.Accessibility),
	}
	for _, e := range m.Edges.Expressions {
		for _, author := range authors(e.Edges.Work) {
			if !slices.ContainsFunc(summary.Authors, func(a AgentSummaryDto) bool { return a.Id == author.Id }) {
				summary.Authors = append(summary.Authors, author)
			}
		}
	}
	return summary
}

type IdentifierDto struct {
	Scheme identifiers.Scheme `json:"scheme" enum:"isbn,issn,doi,lccn,oclc,asin,google_books,open_library,goodreads" doc:"Identifier scheme"`
	Value  string             `json:"value" doc:"The identifier, normalized for its scheme (ISBN-13 without hyphens, ISSN as NNNN-NNNC)"`
}

type ManifestationDto struct {
	Id               uuid.UUID                      `json:"id" doc:"Unique identifier of the manifestation (UUIDv7)"`
	Title            string                         `json:"title" doc:"Title proper (RDA; MARC 245 $a)"`
	Subtitle         string                         `json:"subtitle,omitempty" doc:"Other title information (MARC 245 $b)"`
	PartNumber       string                         `json:"part_number,omitempty" doc:"Number of a part or volume (MARC 245 $n)"`
	PartName         string                         `json:"part_name,omitempty" doc:"Name of a part or volume (MARC 245 $p)"`
	SortTitle        string                         `json:"sort_title,omitempty" doc:"Title for sorting, without leading articles; absent when the title sorts as it is"`
	EditionStatement string                         `json:"edition_statement,omitempty" doc:"Edition statement as printed (RDA; MARC 250)"`
	Description      string                         `json:"description,omitempty" doc:"Description of the edition"`
	Format           string                         `json:"format,omitempty" doc:"Physical or digital format"`
	Accessibility    *AccessibilityDto              `json:"accessibility,omitempty" doc:"How the edition can be read, as its file says (EPUB Accessibility 1.1); absent when it says nothing"`
	PublicationDate  string                         `json:"publication_date,omitempty" doc:"Date of publication (EDTF, ISO 8601-2)"`
	Identifiers      []IdentifierDto                `json:"identifiers" doc:"Standard and provider identifiers of the edition"`
	Contributions    []ManifestationContributionDto `json:"contributions" doc:"Who produced the edition (publisher, preface writer…), in credit order"`
	Expressions      []ExpressionSummaryDto         `json:"expressions" doc:"Expressions the edition embodies; several for an omnibus"`
	CreatedAt        time.Time                      `json:"created_at" doc:"When the record was created (RFC 3339, UTC)"`
	UpdatedAt        time.Time                      `json:"updated_at" doc:"When the record was last changed (RFC 3339, UTC)"`
}

func ManifestationFromEntity(m *ent.Manifestation) *ManifestationDto {
	ids := make([]IdentifierDto, len(m.Edges.Identifiers))
	for i, id := range m.Edges.Identifiers {
		ids[i] = IdentifierDto{Scheme: id.Scheme, Value: id.Identifier}
	}
	expressions := make([]ExpressionSummaryDto, len(m.Edges.Expressions))
	for i, e := range m.Edges.Expressions {
		expressions[i] = expressionSummary(e)
	}
	return &ManifestationDto{
		Id:               m.ID,
		Title:            m.Title,
		Subtitle:         m.Subtitle,
		PartNumber:       m.PartNumber,
		PartName:         m.PartName,
		SortTitle:        m.SortTitle,
		EditionStatement: m.EditionStatement,
		Description:      m.Description,
		Format:           m.Format,
		Accessibility:    accessibilityDto(m.Accessibility),
		PublicationDate:  m.PublicationDate,
		Identifiers:      ids,
		Contributions:    manifestationContributions(m.Edges.Contributions),
		Expressions:      expressions,
		CreatedAt:        m.CreatedAt,
		UpdatedAt:        m.UpdatedAt,
	}
}

type WorkDto struct {
	Id               uuid.UUID             `json:"id" doc:"Unique identifier of the work (UUIDv7)"`
	Title            string                `json:"title" doc:"Preferred title of the work (RDA; MARC 130/240)"`
	SortTitle        string                `json:"sort_title,omitempty" doc:"Title for sorting, without leading articles; absent when the title sorts as it is"`
	Description      string                `json:"description,omitempty" doc:"Description of the work"`
	OriginDate       string                `json:"origin_date,omitempty" doc:"When the work was created or first published (EDTF, ISO 8601-2)"`
	OriginalLanguage string                `json:"original_language,omitempty" doc:"Original language of the work (BCP 47)"`
	OriginCountry    string                `json:"origin_country,omitempty" doc:"Country of origin (ISO 3166-1 alpha-2)"`
	Contributions    []WorkContributionDto `json:"contributions" doc:"Who created the work, in credit order"`
	CreatedAt        time.Time             `json:"created_at" doc:"When the record was created (RFC 3339, UTC)"`
	UpdatedAt        time.Time             `json:"updated_at" doc:"When the record was last changed (RFC 3339, UTC)"`
}

func WorkFromEntity(w *ent.Work) *WorkDto {
	return &WorkDto{
		Id:               w.ID,
		Title:            w.Title,
		SortTitle:        w.SortTitle,
		Description:      w.Description,
		OriginDate:       w.OriginDate,
		OriginalLanguage: w.OriginalLanguage,
		OriginCountry:    deref(w.OriginCountryID),
		Contributions:    workContributions(w.Edges.Contributions),
		CreatedAt:        w.CreatedAt,
		UpdatedAt:        w.UpdatedAt,
	}
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

type ExpressionDto struct {
	Id            uuid.UUID                   `json:"id" doc:"Unique identifier of the expression (UUIDv7)"`
	Title         string                      `json:"title,omitempty" doc:"Title of the expression when it differs from the work's, such as a translated title"`
	SortTitle     string                      `json:"sort_title,omitempty" doc:"Title for sorting, without leading articles"`
	Language      string                      `json:"language" doc:"Language of the text (BCP 47); und when undetermined"`
	Date          string                      `json:"date,omitempty" doc:"When the expression was created, such as the year of a translation (EDTF, ISO 8601-2)"`
	Work          WorkSummaryDto              `json:"work" doc:"Work the expression realizes"`
	Contributions []ExpressionContributionDto `json:"contributions" doc:"Who realized the text (translator, editor…), in credit order"`
	CreatedAt     time.Time                   `json:"created_at" doc:"When the record was created (RFC 3339, UTC)"`
	UpdatedAt     time.Time                   `json:"updated_at" doc:"When the record was last changed (RFC 3339, UTC)"`
}

func ExpressionFromEntity(e *ent.Expression) *ExpressionDto {
	return &ExpressionDto{
		Id:            e.ID,
		Title:         e.Title,
		SortTitle:     e.SortTitle,
		Language:      e.Language,
		Date:          e.Date,
		Work:          WorkSummaryFromEntity(e.Edges.Work),
		Contributions: expressionContributions(e.Edges.Contributions),
		CreatedAt:     e.CreatedAt,
		UpdatedAt:     e.UpdatedAt,
	}
}

type AgentDto struct {
	Id                 uuid.UUID            `json:"id" doc:"Unique identifier of the agent (UUIDv7)"`
	Kind               string               `json:"kind" enum:"person,family,organization,meeting,jurisdiction" doc:"Agent class (BIBFRAME)"`
	Name               string               `json:"name" doc:"Preferred name, in natural order (RDA)"`
	SortName           string               `json:"sort_name,omitempty" doc:"Name in sorting order, inverted for persons (MARC 100 $a)"`
	FullerName         string               `json:"fuller_name,omitempty" doc:"Fuller form of a person's name (RDA; MARC 100 $q)"`
	Gender             string               `json:"gender,omitempty" enum:"male,female" doc:"Gender of a person (ISO/IEC 5218); absent when not known or not applicable"`
	Description        string               `json:"description,omitempty" doc:"Biography of a person, history of a collective agent"`
	BeginDate          string               `json:"begin_date,omitempty" doc:"Birth, founding or start (EDTF, ISO 8601-2)"`
	EndDate            string               `json:"end_date,omitempty" doc:"Death, dissolution or end (EDTF, ISO 8601-2)"`
	BeginCountry       string               `json:"begin_country,omitempty" doc:"Country of birth or founding (ISO 3166-1 alpha-2)"`
	EndCountry         string               `json:"end_country,omitempty" doc:"Country of death or dissolution (ISO 3166-1 alpha-2)"`
	Nationalities      []string             `json:"nationalities" doc:"Citizenships, or the countries a collective agent is associated with (ISO 3166-1 alpha-2)"`
	ResidenceCountries []string             `json:"residence_countries" doc:"Places of residence, or headquarters (ISO 3166-1 alpha-2)"`
	Identifiers        []AgentIdentifierDto `json:"identifiers" doc:"The agent's identifiers in authorities such as Wikidata, Open Library, VIAF and ISNI"`
	CreatedAt          time.Time            `json:"created_at" doc:"When the record was created (RFC 3339, UTC)"`
	UpdatedAt          time.Time            `json:"updated_at" doc:"When the record was last changed (RFC 3339, UTC)"`
}

// AgentFromEntity reads the agent's nationalities, residence countries and
// identifiers (withAgentDetails).
func AgentFromEntity(a *ent.Agent) *AgentDto {
	return &AgentDto{
		Id:                 a.ID,
		Kind:               a.Kind.String(),
		Name:               a.Name,
		SortName:           a.SortName,
		FullerName:         a.FullerName,
		Gender:             a.Gender.String(),
		Description:        a.Description,
		BeginDate:          a.BeginDate,
		EndDate:            a.EndDate,
		BeginCountry:       deref(a.BeginCountryID),
		EndCountry:         deref(a.EndCountryID),
		Nationalities:      countryCodes(a.Edges.Nationalities),
		ResidenceCountries: countryCodes(a.Edges.ResidenceCountries),
		Identifiers:        agentIdentifiers(a.Edges.Identifiers),
		CreatedAt:          a.CreatedAt,
		UpdatedAt:          a.UpdatedAt,
	}
}

type AgentIdentifierDto struct {
	Scheme catalog.AgentIdentifierScheme `json:"scheme" enum:"wikidata,open_library,viaf,isni" doc:"The authority"`
	Value  string                        `json:"value" doc:"The identifier, as the authority writes it"`
}

func agentIdentifiers(identifiers []*ent.AgentIdentifier) []AgentIdentifierDto {
	dtos := make([]AgentIdentifierDto, len(identifiers))
	for i, identifier := range identifiers {
		dtos[i] = AgentIdentifierDto{Scheme: identifier.Scheme, Value: identifier.Value}
	}
	return dtos
}

func countryCodes(countries []*ent.Country) []string {
	codes := make([]string, len(countries))
	for i, c := range countries {
		codes[i] = c.ID
	}
	return codes
}

type AgentNameDto struct {
	Id       uuid.UUID `json:"id" doc:"Unique identifier of the variant name (UUIDv7)"`
	Name     string    `json:"name" doc:"Variant name, in natural order (MARC 4XX)"`
	SortName string    `json:"sort_name,omitempty" doc:"Variant name in sorting order"`
	Language string    `json:"language,omitempty" doc:"Language and script of the name (BCP 47), such as ru-Latn for a transliteration"`
}

func AgentNameFromEntity(n *ent.AgentName) *AgentNameDto {
	return &AgentNameDto{Id: n.ID, Name: n.Name, SortName: n.SortName, Language: n.Language}
}

type AgentRelationDto struct {
	Id          uuid.UUID       `json:"id" doc:"Unique identifier of the relation (UUIDv7)"`
	Source      AgentSummaryDto `json:"source" doc:"Agent the relation reads from: <source> <type> <target>"`
	Type        string          `json:"type" enum:"alternate_identity_of,hierarchical_subordinate_of,predecessor_of,member_of,employee_of,founder_of,related_to,parent_of,spouse_of,sibling_of" doc:"Relationship (RDA Registry agent elements; kinship from GEDCOM X)"`
	Target      AgentSummaryDto `json:"target" doc:"Agent the relation reads to"`
	Description string          `json:"description,omitempty" doc:"Free-text detail about the relationship"`
	BeginDate   string          `json:"begin_date,omitempty" doc:"When the relationship began (EDTF, ISO 8601-2)"`
	EndDate     string          `json:"end_date,omitempty" doc:"When the relationship ended (EDTF, ISO 8601-2)"`
}

func AgentRelationFromEntity(r *ent.AgentRelation) *AgentRelationDto {
	return &AgentRelationDto{
		Id:          r.ID,
		Source:      agentSummary(r.Edges.Source),
		Type:        r.Type.String(),
		Target:      agentSummary(r.Edges.Target),
		Description: r.Description,
		BeginDate:   r.BeginDate,
		EndDate:     r.EndDate,
	}
}

// AccessibilityDto keeps the schema.org vocabularies' own terms, which an
// interface shows in the reader's language, as the W3C's Accessibility
// Metadata Display Guide does.
type AccessibilityDto struct {
	AccessModes           []string   `json:"access_modes,omitempty" doc:"Senses the content needs (schema:accessMode): auditory, chartOnVisual, chemOnVisual, colorDependent, diagramOnVisual, mathOnVisual, musicOnVisual, tactile, textOnVisual, textual or visual"`
	AccessModesSufficient [][]string `json:"access_modes_sufficient,omitempty" doc:"Sets of senses each enough to take in the whole content (schema:accessModeSufficient), each of auditory, tactile, textual or visual"`
	Features              []string   `json:"features,omitempty" doc:"What helps reading (schema:accessibilityFeature), such as alternativeText, MathML, structuralNavigation or tableOfContents"`
	Hazards               []string   `json:"hazards,omitempty" doc:"What may harm some readers, or that nothing does (schema:accessibilityHazard): flashing, motionSimulation, sound, their no…Hazard and unknown…Hazard forms, none or unknown"`
	Summary               string     `json:"summary,omitempty" doc:"The publisher's own account of the edition's accessibility (schema:accessibilitySummary), in the edition's language"`
	ConformsTo            []string   `json:"conforms_to,omitempty" doc:"Standards the edition claims to meet (dcterms:conformsTo), such as EPUB Accessibility 1.1 - WCAG 2.2 Level AA"`
	CertifiedBy           string     `json:"certified_by,omitempty" doc:"Who checked the claim (a11y:certifiedBy)"`
	CertifierCredential   string     `json:"certifier_credential,omitempty" doc:"The certifier's credential (a11y:certifierCredential)"`
	CertifierReport       string     `json:"certifier_report,omitempty" format:"uri" doc:"Address of the certifier's report (a11y:certifierReport)"`
}

func accessibilityDto(a documentsdomain.Accessibility) *AccessibilityDto {
	if a.Empty() {
		return nil
	}
	return &AccessibilityDto{
		AccessModes:           a.AccessModes,
		AccessModesSufficient: a.AccessModesSufficient,
		Features:              a.Features,
		Hazards:               a.Hazards,
		Summary:               a.Summary,
		ConformsTo:            a.ConformsTo,
		CertifiedBy:           a.CertifiedBy,
		CertifierCredential:   a.CertifierCredential,
		CertifierReport:       a.CertifierReport,
	}
}
