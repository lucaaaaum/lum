// Package openlibrary looks publications up in Open Library
// (https://openlibrary.org), the Internet Archive's open catalog.
package openlibrary

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"lum/internal/domain/documents"
)

// maxAuthors bounds the author records fetched per lookup; collected works
// can list dozens, and Open Library asks clients not to flood it.
const maxAuthors = 5

// maxResponseBytes bounds what is read from a response, which comes from a
// server lum does not control.
const maxResponseBytes = 4 << 20

type Source struct {
	baseURL   string
	client    *http.Client
	userAgent string
}

// New returns a source that queries the Open Library API at baseURL
// ("https://openlibrary.org"). Open Library asks clients to identify
// themselves, hence the User-Agent.
func New(baseURL string, client *http.Client, userAgent string) *Source {
	return &Source{
		baseURL:   strings.TrimSuffix(baseURL, "/"),
		client:    client,
		userAgent: userAgent,
	}
}

func (s *Source) Lookup(ctx context.Context, query documents.MetadataQuery) (*documents.Metadata, error) {
	if query.ISBN != "" {
		return s.lookupEdition(ctx, query.ISBN)
	}
	if query.Title != "" {
		return s.searchWork(ctx, query.Title, query.Author)
	}
	return nil, documents.ErrNotFound
}

type edition struct {
	Title       string      `json:"title"`
	Subtitle    string      `json:"subtitle"`
	Publishers  []string    `json:"publishers"`
	PublishDate string      `json:"publish_date"`
	Languages   []reference `json:"languages"`
	Authors     []reference `json:"authors"`
	Works       []reference `json:"works"`
	ISBN13      []string    `json:"isbn_13"`
	ISBN10      []string    `json:"isbn_10"`
	Key         string      `json:"key"`
	Description text        `json:"description"`
}

type reference struct {
	Key string `json:"key"`
}

func (r reference) id(prefix string) string {
	return strings.TrimPrefix(r.Key, prefix)
}

// text reads Open Library's descriptions, which are either a string or a
// {"type": "/type/text", "value": "..."} object.
type text string

func (t *text) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		*t = text(s)
		return nil
	}
	var typed struct {
		Value string `json:"value"`
	}
	if err := json.Unmarshal(data, &typed); err != nil {
		return err
	}
	*t = text(typed.Value)
	return nil
}

type workRecord struct {
	Title            string `json:"title"`
	Subtitle         string `json:"subtitle"`
	Description      text   `json:"description"`
	FirstPublishDate string `json:"first_publish_date"`
	Authors          []struct {
		Author reference `json:"author"`
	} `json:"authors"`
}

type author struct {
	Name string `json:"name"`
}

func (s *Source) lookupEdition(ctx context.Context, isbn string) (*documents.Metadata, error) {
	var e edition
	if err := s.get(ctx, "/isbn/"+url.PathEscape(isbn)+".json", &e); err != nil {
		return nil, err
	}
	return s.describe(ctx, e)
}

// describe adds to what an edition's record says what its work's and
// authors' records do.
func (s *Source) describe(ctx context.Context, e edition) (*documents.Metadata, error) {
	meta := e.metadata()
	authors := e.Authors
	if len(e.Works) > 0 {
		var w workRecord
		if err := s.get(ctx, e.Works[0].Key+".json", &w); err != nil && !errors.Is(err, documents.ErrNotFound) {
			return nil, err
		}
		meta.WorkDescription = plain(w.Description)
		meta.OriginDate = edtfDate(w.FirstPublishDate)
		if len(authors) == 0 {
			authors = w.authors()
		}
	}
	contributors, err := s.authors(ctx, authors)
	if err != nil {
		return nil, err
	}
	meta.Contributors = contributors
	return meta, nil
}

func (e edition) metadata() *documents.Metadata {
	meta := &documents.Metadata{
		Subtitle:    e.Subtitle,
		Date:        edtfDate(e.PublishDate),
		Description: plain(e.Description),
	}
	if e.Title != "" {
		meta.Titles = []string{e.Title}
	}
	if len(e.Publishers) > 0 {
		meta.Publisher = e.Publishers[0]
	}
	for _, language := range e.Languages {
		meta.Languages = append(meta.Languages, language.id("/languages/"))
	}
	for _, value := range append(e.ISBN13, e.ISBN10...) {
		meta.Identifiers = append(meta.Identifiers, documents.Identifier{Scheme: "isbn", Value: value})
	}
	if id := e.id(); id != "" {
		meta.Identifiers = append(meta.Identifiers, documents.Identifier{Scheme: "open_library", Value: id})
	}
	return meta
}

func (e edition) id() string {
	return reference{Key: e.Key}.id("/books/")
}

func (w workRecord) authors() []reference {
	var authors []reference
	for _, a := range w.Authors {
		authors = append(authors, a.Author)
	}
	return authors
}

func (s *Source) authors(ctx context.Context, references []reference) ([]documents.Contributor, error) {
	var contributors []documents.Contributor
	for _, r := range references[:min(len(references), maxAuthors)] {
		var a author
		err := s.get(ctx, r.Key+".json", &a)
		if errors.Is(err, documents.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		contributors = append(contributors, authorContributor(a.Name))
	}
	return contributors, nil
}

func authorContributor(name string) documents.Contributor {
	return documents.Contributor{
		Name:    name,
		Roles:   []documents.Role{{Value: "aut", Scheme: documents.RelatorScheme}},
		Creator: true,
	}
}

type searchResult struct {
	Docs []struct {
		Key              string   `json:"key"`
		AuthorName       []string `json:"author_name"`
		FirstPublishYear int      `json:"first_publish_year"`
	} `json:"docs"`
}

// A search finds a Work, never a particular edition, so the answer carries
// only Work-level data: authors, the first publication and the description.
func (s *Source) searchWork(ctx context.Context, title, authorName string) (*documents.Metadata, error) {
	query := url.Values{
		"title":  {title},
		"limit":  {"1"},
		"fields": {"key,author_name,first_publish_year"},
	}
	if authorName != "" {
		query.Set("author", authorName)
	}
	var result searchResult
	if err := s.get(ctx, "/search.json?"+query.Encode(), &result); err != nil {
		return nil, err
	}
	if len(result.Docs) == 0 {
		return nil, documents.ErrNotFound
	}
	doc := result.Docs[0]
	meta := &documents.Metadata{}
	if doc.FirstPublishYear > 0 {
		meta.OriginDate = fmt.Sprintf("%04d", doc.FirstPublishYear)
	}
	for _, name := range doc.AuthorName[:min(len(doc.AuthorName), maxAuthors)] {
		meta.Contributors = append(meta.Contributors, authorContributor(name))
	}
	if doc.Key != "" {
		var w workRecord
		if err := s.get(ctx, doc.Key+".json", &w); err != nil && !errors.Is(err, documents.ErrNotFound) {
			return nil, err
		}
		meta.WorkDescription = plain(w.Description)
	}
	return meta, nil
}

func (s *Source) get(ctx context.Context, path string, v any) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, s.baseURL+path, nil)
	if err != nil {
		return err
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", s.userAgent)
	response, err := s.client.Do(request)
	if err != nil {
		return fmt.Errorf("open library: %w", err)
	}
	defer response.Body.Close()
	switch {
	case response.StatusCode == http.StatusNotFound:
		return documents.ErrNotFound
	case response.StatusCode != http.StatusOK:
		return fmt.Errorf("open library: GET %s: %s", path, response.Status)
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, maxResponseBytes)).Decode(v); err != nil {
		return fmt.Errorf("open library: decoding %s: %w", path, err)
	}
	return nil
}

var publishDateLayouts = []struct {
	layout string
	format string
}{
	{"2006-01-02", "2006-01-02"},
	{"January 2, 2006", "2006-01-02"},
	{"Jan 2, 2006", "2006-01-02"},
	{"2 January 2006", "2006-01-02"},
	{"2006-01", "2006-01"},
	{"January 2006", "2006-01"},
	{"Jan 2006", "2006-01"},
	{"2006", "2006"},
}

var year = regexp.MustCompile(`(?:^|\D)(\d{4})(?:\D|$)`)

// edtfDate turns the free-text dates Open Library records ("March 1, 2019",
// "c1899") into EDTF, keeping only the precision the text gives.
func edtfDate(s string) string {
	s = strings.TrimSpace(s)
	for _, l := range publishDateLayouts {
		if t, err := time.Parse(l.layout, s); err == nil {
			return t.Format(l.format)
		}
	}
	if match := year.FindStringSubmatch(s); match != nil {
		return match[1]
	}
	return ""
}
