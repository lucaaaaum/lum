package catalog

import (
	"context"
	"errors"
)

// AgentSourceName names an external source of agents' profiles in the
// settings that list them.
type AgentSourceName string

const AgentSourceWikimedia AgentSourceName = "wikimedia"

func (AgentSourceName) Values() []string {
	return []string{string(AgentSourceWikimedia)}
}

// AgentSource finds an Agent in an external source and returns what it knows
// of them: a portrait, biographies and quotes. It returns ErrAgentNotFound
// when it has no record it can tell is the same agent.
type AgentSource interface {
	Profile(ctx context.Context, query AgentQuery) (*AgentProfile, error)
}

// AgentQuery is all a lookup sends: the agent's names and the years of their
// birth and death, which tell homonyms apart, and the languages wanted.
type AgentQuery struct {
	Name     string
	SortName string
	// BeginYear and EndYear are nil when the catalog does not know them.
	BeginYear *int
	EndYear   *int
	// Languages are the BCP 47 tags the texts are wanted in, in order of
	// preference.
	Languages []string
}

// AgentProfile is what an external source knows of an agent. Every text and
// the portrait carry their own credit and license, since sources mix works
// under different licenses.
type AgentProfile struct {
	// Identifier is the agent's identifier in the source (a Wikidata item).
	Identifier string
	URL        string
	Portrait   *Portrait
	Texts      []ProfileText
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
