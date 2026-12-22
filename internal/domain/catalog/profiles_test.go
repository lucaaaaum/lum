package catalog

import (
	"reflect"
	"testing"
)

func TestFillMissingKeepsWhatTheFirstSourceFound(t *testing.T) {
	first := &Portrait{MediaType: "image/jpeg"}
	profile := AgentProfile{
		Identifiers: []AgentIdentifier{{Scheme: AgentIdentifierOpenLibrary, Value: "OL1A"}},
		Texts:       []ProfileText{{Kind: ProfileTextBiography, Language: "en", Text: "First."}},
	}
	profile.FillMissing(AgentProfile{
		Identifiers: []AgentIdentifier{
			{Scheme: AgentIdentifierOpenLibrary, Value: "OL2A"},
			{Scheme: AgentIdentifierWikidata, Value: "Q311145"},
			{Scheme: AgentIdentifierVIAF},
		},
		Portrait: first,
		Texts: []ProfileText{
			{Kind: ProfileTextBiography, Language: "en", Text: "Second."},
			{Kind: ProfileTextBiography, Language: "pt", Text: "Segunda."},
			{Kind: ProfileTextQuote, Language: "en", Text: "Quote."},
		},
	})
	profile.FillMissing(AgentProfile{Portrait: &Portrait{MediaType: "image/png"}})

	want := AgentProfile{
		Identifiers: []AgentIdentifier{
			{Scheme: AgentIdentifierOpenLibrary, Value: "OL1A"},
			{Scheme: AgentIdentifierWikidata, Value: "Q311145"},
		},
		Portrait: first,
		Texts: []ProfileText{
			{Kind: ProfileTextBiography, Language: "en", Text: "First."},
			{Kind: ProfileTextBiography, Language: "pt", Text: "Segunda."},
			{Kind: ProfileTextQuote, Language: "en", Text: "Quote."},
		},
	}
	if !reflect.DeepEqual(profile, want) {
		t.Errorf("FillMissing:\n got %+v\nwant %+v", profile, want)
	}
	query := AgentQuery{Identifiers: profile.Identifiers}
	if query.Identifier(AgentIdentifierWikidata) != "Q311145" || query.Identifier(AgentIdentifierISNI) != "" {
		t.Errorf("Identifier = %q, %q", query.Identifier(AgentIdentifierWikidata), query.Identifier(AgentIdentifierISNI))
	}
}
