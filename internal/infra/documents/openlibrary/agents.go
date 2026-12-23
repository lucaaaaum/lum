package openlibrary

import (
	"context"
	"errors"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"lum/internal/domain/catalog"
	"lum/internal/domain/documents"
)

// maxEditions bounds the editions read to identify one agent.
const maxEditions = 3

// Profile identifies an agent in Open Library: by the author record the
// query already names, else through an edition of their works the catalog
// holds, else by a search of their name whose years match the catalog's.
// It answers identifiers alone: an author record links to Wikidata, VIAF and
// ISNI, which the sources asked after it read. Its photos and biographies
// are left out, since Open Library records no license for them.
func (s *Source) Profile(ctx context.Context, query catalog.AgentQuery) (*catalog.AgentProfile, error) {
	found, err := s.findAuthor(ctx, query)
	if err != nil {
		return nil, err
	}
	return &catalog.AgentProfile{Identifiers: found.identifiers()}, nil
}

type authorRecord struct {
	Key            string            `json:"key"`
	Name           string            `json:"name"`
	PersonalName   string            `json:"personal_name"`
	AlternateNames []string          `json:"alternate_names"`
	RemoteIds      map[string]string `json:"remote_ids"`
}

func (s *Source) findAuthor(ctx context.Context, query catalog.AgentQuery) (*authorRecord, error) {
	if id := query.Identifier(catalog.AgentIdentifierOpenLibrary); id != "" {
		found, err := s.author(ctx, "/authors/"+url.PathEscape(id))
		if found != nil || err != nil {
			return found, err
		}
	}
	for _, isbn := range query.ISBNs[:min(len(query.ISBNs), maxEditions)] {
		found, err := s.authorOfEdition(ctx, isbn, query)
		if found != nil || err != nil {
			return found, err
		}
	}
	return s.searchAuthor(ctx, query)
}

func (s *Source) author(ctx context.Context, key string) (*authorRecord, error) {
	var found authorRecord
	err := s.get(ctx, key+".json", &found)
	if errors.Is(err, documents.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &found, nil
}

// authorOfEdition reads the edition's authors, or its work's, and keeps the
// one named as the agent is.
func (s *Source) authorOfEdition(ctx context.Context, isbn string, query catalog.AgentQuery) (*authorRecord, error) {
	var e edition
	err := s.get(ctx, "/isbn/"+url.PathEscape(isbn)+".json", &e)
	if errors.Is(err, documents.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	references := e.Authors
	if len(references) == 0 && len(e.Works) > 0 {
		var w workRecord
		if err := s.get(ctx, e.Works[0].Key+".json", &w); err != nil && !errors.Is(err, documents.ErrNotFound) {
			return nil, err
		}
		for _, a := range w.Authors {
			references = append(references, a.Author)
		}
	}
	for _, reference := range references[:min(len(references), maxAuthors)] {
		found, err := s.author(ctx, reference.Key)
		if err != nil {
			return nil, err
		}
		if found != nil && found.isNamed(query) {
			return found, nil
		}
	}
	return nil, nil
}

// isNamed tells whether the record names the agent, whichever of its names
// and the catalog's agree, ignoring case, accents and punctuation.
func (a authorRecord) isNamed(query catalog.AgentQuery) bool {
	keys := []string{catalog.MatchKey(query.Name), catalog.MatchKey(query.SortName)}
	for _, name := range append([]string{a.Name, a.PersonalName}, a.AlternateNames...) {
		if key := catalog.MatchKey(name); key != "" && slices.Contains(keys, key) {
			return true
		}
	}
	return false
}

// searchAuthor searches the agent's name, which only identifies them when
// the catalog knows their years: a name alone matches too many people.
func (s *Source) searchAuthor(ctx context.Context, query catalog.AgentQuery) (*authorRecord, error) {
	if query.BeginYear == nil && query.EndYear == nil {
		return nil, catalog.ErrAgentNotFound
	}
	parameters := url.Values{
		"q":      {query.Name},
		"limit":  {"5"},
		"fields": {"key,birth_date,death_date"},
	}
	var result struct {
		Docs []struct {
			Key       string `json:"key"`
			BirthDate string `json:"birth_date"`
			DeathDate string `json:"death_date"`
		} `json:"docs"`
	}
	if err := s.get(ctx, "/search/authors.json?"+parameters.Encode(), &result); err != nil {
		if errors.Is(err, documents.ErrNotFound) {
			return nil, catalog.ErrAgentNotFound
		}
		return nil, err
	}
	for _, doc := range result.Docs {
		if sameYear(query.BeginYear, doc.BirthDate) && sameYear(query.EndYear, doc.DeathDate) {
			found, err := s.author(ctx, "/authors/"+strings.TrimPrefix(doc.Key, "/authors/"))
			if found != nil || err != nil {
				return found, err
			}
		}
	}
	return nil, catalog.ErrAgentNotFound
}

var yearInText = regexp.MustCompile(`\b\d{3,4}\b`)

// sameYear reads the year in Open Library's free-text dates ("21 June 1839")
// and allows a year's difference, as sources disagree near the turn of one.
func sameYear(known *int, date string) bool {
	if known == nil {
		return true
	}
	year, err := strconv.Atoi(yearInText.FindString(date))
	return err == nil && year >= *known-1 && year <= *known+1
}

// remoteSchemes are the identifiers an author record links to, by the name
// Open Library gives them.
var remoteSchemes = map[string]catalog.AgentIdentifierScheme{
	"wikidata": catalog.AgentIdentifierWikidata,
	"viaf":     catalog.AgentIdentifierVIAF,
	"isni":     catalog.AgentIdentifierISNI,
}

func (a authorRecord) identifiers() []catalog.AgentIdentifier {
	identifiers := []catalog.AgentIdentifier{{Scheme: catalog.AgentIdentifierOpenLibrary, Value: strings.TrimPrefix(a.Key, "/authors/")}}
	for _, name := range []string{"wikidata", "viaf", "isni"} {
		if value := strings.ReplaceAll(a.RemoteIds[name], " ", ""); value != "" {
			identifiers = append(identifiers, catalog.AgentIdentifier{Scheme: remoteSchemes[name], Value: value})
		}
	}
	return identifiers
}
