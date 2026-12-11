package documents

import (
	"context"
	"io"
	"lum/internal/domain/identifiers"
	"slices"
	"strings"

	"github.com/sfomuseum/go-edtf"
	"github.com/sfomuseum/go-edtf/parser"
	"golang.org/x/text/language"
)

// StorageService keeps file contents under slash-separated paths relative to
// the storage root. Store never overwrites: it fails with fs.ErrExist when the
// path is taken, so callers pick another name instead of losing a file.
type StorageService interface {
	Store(ctx context.Context, path string, content io.Reader) error
	Delete(ctx context.Context, path string) error
}

type MetadataService interface {
	FetchByISBN(ctx context.Context, isbn string) (*Metadata, error)
	FetchByISSN(ctx context.Context, issn string) (*Metadata, error)
	FetchByTitle(ctx context.Context, title string) (*Metadata, error)
}

type Metadata struct {
	Titles       []string
	Subtitle     string
	Contributors []Contributor
	Languages    []string
	Publisher    string
	Date         string
	Identifiers  []Identifier
	Description  string
}

type Contributor struct {
	Name     string
	SortName string
	Role     string
	// Creator tells a Dublin Core creator, primarily responsible for the
	// resource, from a contributor, the only hint of authorship when the
	// file declares no role.
	Creator bool
}

type Identifier struct {
	Scheme string
	Value  string
}

type MetadataExtractor interface {
	Extract(ctx context.Context, r io.ReaderAt, size int64) (*Metadata, error)
}

func (m *Metadata) GetISBN() string {
	for _, identifier := range m.Identifiers {
		if identifier.Scheme == string(identifiers.SchemeISBN) {
			return identifier.Value
		}
	}
	return ""
}

func (m *Metadata) GetISSN() string {
	for _, identifier := range m.Identifiers {
		if identifier.Scheme == string(identifiers.SchemeISSN) {
			return identifier.Value
		}
	}
	return ""
}

func (m *Metadata) GetTitle() string {
	if len(m.Titles) > 0 {
		return m.Titles[0]
	}
	return ""
}

func (m *Metadata) FillMissingProperties(other Metadata) {
	if len(m.Titles) == 0 {
		m.Titles = other.Titles
	}
	if m.Subtitle == "" {
		m.Subtitle = other.Subtitle
	}
	if len(m.Contributors) == 0 {
		m.Contributors = other.Contributors
	}
	if len(m.Languages) == 0 {
		m.Languages = other.Languages
	}
	if m.Publisher == "" {
		m.Publisher = other.Publisher
	}
	if m.Date == "" {
		m.Date = other.Date
	}
	if len(m.Identifiers) == 0 {
		m.Identifiers = other.Identifiers
	}
	if m.Description == "" {
		m.Description = other.Description
	}
}

func (m *Metadata) HasMissingProperties() bool {
	return len(m.Titles) == 0 ||
		m.Subtitle == "" ||
		len(m.Contributors) == 0 ||
		len(m.Languages) == 0 ||
		m.Publisher == "" ||
		m.Date == "" ||
		len(m.Identifiers) == 0 ||
		m.Description == ""
}

func (m *Metadata) CleanAndFormat() {
	m.Titles = cleanTitles(m.Titles)
	m.Subtitle = collapseSpaces(m.Subtitle)
	m.Contributors = cleanContributors(m.Contributors)
	m.Languages = cleanLanguages(m.Languages)
	m.Publisher = collapseSpaces(m.Publisher)
	m.Date = cleanDate(m.Date)
	m.Identifiers = cleanIdentifiers(m.Identifiers)
	m.Description = strings.TrimSpace(m.Description)
}

func cleanTitles(titles []string) []string {
	var cleaned []string
	for _, title := range titles {
		if title = collapseSpaces(title); title != "" {
			cleaned = append(cleaned, title)
		}
	}
	return cleaned
}

func collapseSpaces(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// The same name with the same role would break the contribution's unique
// index, and agents are matched by name regardless of case.
func cleanContributors(contributors []Contributor) []Contributor {
	var cleaned []Contributor
	seen := map[Contributor]bool{}
	for _, c := range contributors {
		c = Contributor{
			Name:     collapseSpaces(c.Name),
			SortName: collapseSpaces(c.SortName),
			Role:     cleanRole(c.Role, c.Creator),
			Creator:  c.Creator,
		}
		key := Contributor{Name: strings.ToLower(c.Name), Role: c.Role}
		if c.Name == "" || seen[key] {
			continue
		}
		seen[key] = true
		cleaned = append(cleaned, c)
	}
	return cleaned
}

// A declared role always wins. Without one, Dublin Core's creator is the
// author (MARC aut) and anyone else an unspecified contributor (MARC ctb).
func cleanRole(role string, creator bool) string {
	role = strings.ToLower(collapseSpaces(role))
	switch {
	case role != "":
		return role
	case creator:
		return "aut"
	default:
		return "ctb"
	}
}

func cleanLanguages(languages []string) []string {
	var cleaned []string
	for _, l := range languages {
		tag, err := language.Parse(strings.TrimSpace(l))
		if err != nil {
			continue
		}
		if canonical := tag.String(); !slices.Contains(cleaned, canonical) {
			cleaned = append(cleaned, canonical)
		}
	}
	return cleaned
}

// Files often carry a full timestamp ("2019-03-01T00:00:00Z"), but a
// publication date is a calendar date: a time zone could shift it by a day.
func cleanDate(date string) string {
	date, _, _ = strings.Cut(strings.TrimSpace(date), "T")
	if date == edtf.OPEN || !parser.IsValid(date) {
		return ""
	}
	return date
}

func cleanIdentifiers(identifiers []Identifier) []Identifier {
	var cleaned []Identifier
	for _, id := range identifiers {
		id, ok := cleanIdentifier(id)
		if ok && !slices.Contains(cleaned, id) {
			cleaned = append(cleaned, id)
		}
	}
	return cleaned
}

func cleanIdentifier(id Identifier) (Identifier, bool) {
	id.Scheme = strings.ToLower(strings.TrimSpace(id.Scheme))
	id.Value = strings.TrimSpace(id.Value)
	scheme := identifiers.Scheme(id.Scheme)
	if id.Value == "" || !scheme.IsValid() {
		return Identifier{}, false
	}
	var err error
	id.Value, err = scheme.Normalize(id.Value)
	return id, err == nil
}
