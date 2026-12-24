package openlibrary

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"unicode/utf8"

	"lum/internal/domain/documents"
	"lum/internal/domain/identifiers"
)

// minQueryLength is the shortest text Open Library's general search takes; a
// shorter one, such as "It", is searched as a title.
const minQueryLength = 3

// recordId reads the id of a work (OL…W) or an edition (OL…M), alone or in
// the address of its page.
var recordId = regexp.MustCompile(`^(?:(?:https?://)?(?:www\.)?openlibrary\.org/(?:works|books)/)?(OL[0-9]+[WM])(?:[/?#.].*)?$`)

func (s *Source) Search(ctx context.Context, text string, offset, limit int) (*documents.Candidates, error) {
	if match := recordId.FindStringSubmatch(text); match != nil {
		return s.single(ctx, offset, func() (*documents.Metadata, string, error) {
			meta, err := s.Fetch(ctx, match[1])
			return meta, match[1], err
		})
	}
	if isbn, err := identifiers.NormalizeISBN(text); err == nil {
		return s.single(ctx, offset, func() (*documents.Metadata, string, error) {
			var e edition
			if err := s.get(ctx, "/isbn/"+isbn+".json", &e); err != nil {
				return nil, "", err
			}
			meta, err := s.describe(ctx, e)
			return meta, e.id(), err
		})
	}
	return s.searchWorks(ctx, text, offset, limit)
}

// single is a search that names one record, so it finds that one or none.
func (s *Source) single(ctx context.Context, offset int, find func() (*documents.Metadata, string, error)) (*documents.Candidates, error) {
	meta, id, err := find()
	if errors.Is(err, documents.ErrNotFound) {
		return &documents.Candidates{}, nil
	}
	if err != nil {
		return nil, err
	}
	found := &documents.Candidates{Total: 1}
	if offset == 0 {
		found.Items = []documents.Candidate{s.candidate(id, *meta)}
	}
	return found, nil
}

// candidate shows a record as its metadata, cleaned, describes it.
func (s *Source) candidate(id string, meta documents.Metadata) documents.Candidate {
	title := meta.GetTitle()
	meta.CleanAndFormat()
	found := documents.Candidate{
		Id:        id,
		Kind:      documents.CandidateEdition,
		Title:     title,
		Subtitle:  meta.Subtitle,
		Date:      meta.Date,
		Publisher: meta.Publisher,
		Languages: meta.Languages,
		Url:       s.baseURL + "/books/" + id,
	}
	if isWork(id) {
		found.Kind = documents.CandidateWork
		found.Date = meta.OriginDate
		found.Url = s.baseURL + "/works/" + id
	}
	for _, c := range meta.Contributors {
		found.Authors = append(found.Authors, c.Name)
	}
	for _, identifier := range meta.Identifiers {
		if identifier.Scheme == string(identifiers.SchemeISBN) {
			found.ISBN = identifier.Value
			break
		}
	}
	return found
}

func isWork(id string) bool {
	return id != "" && id[len(id)-1] == 'W'
}

func (s *Source) searchWorks(ctx context.Context, text string, offset, limit int) (*documents.Candidates, error) {
	parameter := "q"
	if utf8.RuneCountInString(text) < minQueryLength {
		parameter = "title"
	}
	query := url.Values{
		parameter: {text},
		"offset":  {strconv.Itoa(offset)},
		"limit":   {strconv.Itoa(limit)},
		"fields":  {"key,title,subtitle,author_name,first_publish_year,edition_count"},
	}
	var result struct {
		Total int `json:"num_found"`
		Docs  []struct {
			Key              string   `json:"key"`
			Title            string   `json:"title"`
			Subtitle         string   `json:"subtitle"`
			AuthorName       []string `json:"author_name"`
			FirstPublishYear int      `json:"first_publish_year"`
			EditionCount     int      `json:"edition_count"`
		} `json:"docs"`
	}
	if err := s.get(ctx, "/search.json?"+query.Encode(), &result); err != nil {
		return nil, err
	}
	found := &documents.Candidates{Total: result.Total}
	for _, doc := range result.Docs {
		id := reference{Key: doc.Key}.id("/works/")
		candidate := documents.Candidate{
			Id:           id,
			Kind:         documents.CandidateWork,
			Title:        doc.Title,
			Subtitle:     doc.Subtitle,
			Authors:      doc.AuthorName[:min(len(doc.AuthorName), maxAuthors)],
			EditionCount: doc.EditionCount,
			Url:          s.baseURL + "/works/" + id,
		}
		if doc.FirstPublishYear > 0 {
			candidate.Date = fmt.Sprintf("%04d", doc.FirstPublishYear)
		}
		found.Items = append(found.Items, candidate)
	}
	return found, nil
}

func (s *Source) Editions(ctx context.Context, workId string, offset, limit int) (*documents.Candidates, error) {
	if !recordId.MatchString(workId) || !isWork(workId) {
		return nil, documents.ErrNotFound
	}
	query := url.Values{"offset": {strconv.Itoa(offset)}, "limit": {strconv.Itoa(limit)}}
	var result struct {
		Size    int       `json:"size"`
		Entries []edition `json:"entries"`
	}
	if err := s.get(ctx, "/works/"+url.PathEscape(workId)+"/editions.json?"+query.Encode(), &result); err != nil {
		return nil, err
	}
	found := &documents.Candidates{Total: result.Size}
	for _, e := range result.Entries {
		found.Items = append(found.Items, s.candidate(e.id(), *e.metadata()))
	}
	return found, nil
}

// Fetch reads an edition with its work, or a work alone, which leaves the
// edition's publisher, date and identifiers unknown.
func (s *Source) Fetch(ctx context.Context, id string) (*documents.Metadata, error) {
	match := recordId.FindStringSubmatch(id)
	if match == nil || match[1] != id {
		return nil, documents.ErrNotFound
	}
	if isWork(id) {
		return s.fetchWork(ctx, id)
	}
	var e edition
	if err := s.get(ctx, "/books/"+id+".json", &e); err != nil {
		return nil, err
	}
	return s.describe(ctx, e)
}

func (s *Source) fetchWork(ctx context.Context, id string) (*documents.Metadata, error) {
	var w workRecord
	if err := s.get(ctx, "/works/"+id+".json", &w); err != nil {
		return nil, err
	}
	meta := &documents.Metadata{
		Subtitle:        w.Subtitle,
		WorkDescription: plain(w.Description),
		OriginDate:      edtfDate(w.FirstPublishDate),
	}
	if w.Title != "" {
		meta.Titles = []string{w.Title}
	}
	contributors, err := s.authors(ctx, w.authors())
	if err != nil {
		return nil, err
	}
	meta.Contributors = contributors
	return meta, nil
}
