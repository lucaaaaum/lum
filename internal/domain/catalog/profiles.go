package catalog

import (
	"context"
	"errors"
	"slices"
)

// AgentSourceName names an external source of agents' profiles in the
// settings that list them.
type AgentSourceName string

const (
	AgentSourceOpenLibrary AgentSourceName = "openlibrary"
	AgentSourceWikimedia   AgentSourceName = "wikimedia"
)

func (AgentSourceName) Values() []string {
	return []string{string(AgentSourceOpenLibrary), string(AgentSourceWikimedia)}
}

// AgentSource finds an Agent in an external source and returns what it knows
// of them: identifiers, a portrait, biographies and quotes, any of which may
// be missing. It returns ErrAgentNotFound when it has no record it can tell
// is the same agent. Sources are asked in turn, each receiving the
// identifiers the ones before it found, so a source that only identifies
// agents lets the next one skip guessing among homonyms.
type AgentSource interface {
	Profile(ctx context.Context, query AgentQuery) (*AgentProfile, error)
}

// AgentQuery is all a lookup sends: the agent's names, the years of their
// birth and death, the identifiers known so far and the ISBNs of editions of
// their works, which tell homonyms apart, and the languages wanted.
type AgentQuery struct {
	Name     string
	SortName string
	// BeginYear and EndYear are nil when the catalog does not know them.
	BeginYear   *int
	EndYear     *int
	Identifiers []AgentIdentifier
	ISBNs       []string
	// Languages are the BCP 47 tags the texts are wanted in, in order of
	// preference.
	Languages []string
}

// Identifier returns the value of the scheme's identifier, or "".
func (q AgentQuery) Identifier(scheme AgentIdentifierScheme) string {
	return identifierIn(q.Identifiers, scheme)
}

func identifierIn(identifiers []AgentIdentifier, scheme AgentIdentifierScheme) string {
	for _, identifier := range identifiers {
		if identifier.Scheme == scheme {
			return identifier.Value
		}
	}
	return ""
}

// AgentIdentifierScheme names an authority that identifies agents.
type AgentIdentifierScheme string

const (
	// Wikidata items, such as Q311145.
	AgentIdentifierWikidata AgentIdentifierScheme = "wikidata"
	// Open Library authors, such as OL1234A.
	AgentIdentifierOpenLibrary AgentIdentifierScheme = "open_library"
	// VIAF clusters (OCLC), which gather national libraries' records.
	AgentIdentifierVIAF AgentIdentifierScheme = "viaf"
	// ISNI (ISO 27729), 16 characters without spaces.
	AgentIdentifierISNI AgentIdentifierScheme = "isni"
)

func (AgentIdentifierScheme) Values() []string {
	return []string{
		string(AgentIdentifierWikidata),
		string(AgentIdentifierOpenLibrary),
		string(AgentIdentifierVIAF),
		string(AgentIdentifierISNI),
	}
}

// AgentIdentifier is an agent's identifier in an authority.
type AgentIdentifier struct {
	Scheme AgentIdentifierScheme
	Value  string
}

// AgentProfile is what external sources know of an agent. Every text and
// the portrait carry their own credit and license, since sources mix works
// under different licenses.
type AgentProfile struct {
	Identifiers []AgentIdentifier
	Portrait    *Portrait
	Texts       []ProfileText
}

// FillMissing adds what other knows and the profile lacks: identifiers of
// other schemes, a portrait, and texts of a kind and language it has none
// of. What the profile has is kept, so the source asked first wins.
func (p *AgentProfile) FillMissing(other AgentProfile) {
	for _, identifier := range other.Identifiers {
		if identifier.Value != "" && identifierIn(p.Identifiers, identifier.Scheme) == "" {
			p.Identifiers = append(p.Identifiers, identifier)
		}
	}
	if p.Portrait == nil {
		p.Portrait = other.Portrait
	}
	for _, text := range other.Texts {
		if !slices.ContainsFunc(p.Texts, func(have ProfileText) bool {
			return have.Kind == text.Kind && have.Language == text.Language
		}) {
			p.Texts = append(p.Texts, text)
		}
	}
}

// ProfileTextKind tells what a profile's text is.
type ProfileTextKind string

const (
	ProfileTextBiography ProfileTextKind = "biography"
	ProfileTextQuote     ProfileTextKind = "quote"
)

func (ProfileTextKind) Values() []string {
	return []string{string(ProfileTextBiography), string(ProfileTextQuote)}
}

// ProfileText is a biography or a quote, in one language, with what its
// license asks to be shown with it.
type ProfileText struct {
	Kind     ProfileTextKind
	Language string
	Text     string
	Credit   License
}

// Portrait is an image of the agent and its credit.
type Portrait struct {
	MediaType string
	Content   []byte
	Width     int
	Height    int
	Credit    License
}

// License is what reusing a work asks: who made it, under which license, and
// where it came from.
type License struct {
	Creator    string
	Name       string
	URL        string
	Source     string
	SourceName string
}

// ErrAgentNotFound is returned when a source has no record of the agent.
var ErrAgentNotFound = errors.New("agent not found in the source")
