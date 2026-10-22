package documents

import (
	"context"
	"fmt"
	"io"
	"lum/ent"
	"lum/ent/manifestation"
	"lum/ent/manifestationidentifier"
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
}

type Identifier struct {
	Scheme string
	Value  string
}

type MetadataExtractor interface {
	Extract(ctx context.Context, r io.ReaderAt, size int64) (*Metadata, error)
}

type MetadataToEntityMapper struct {
	metadataServices []MetadataService
}

func NewMetadataToEntityMapper() MetadataToEntityMapper {
	return MetadataToEntityMapper{
		metadataServices: []MetadataService{},
	}
}

func (mem MetadataToEntityMapper) GetManifestationFromMetadata(ctx context.Context, entClient *ent.Client, meta Metadata) (*ent.Manifestation, error) {
	isbn := meta.GetISBN()
	title := meta.GetTitle()
	if isbn == "" || title == "" {
		return nil, nil
	}

	existing, err := entClient.Manifestation.
		Query().
		Where(manifestation.HasIdentifiersWith(
			manifestationidentifier.SchemeEQ(manifestationidentifier.SchemeIsbn),
			manifestationidentifier.IdentifierEQ(isbn),
		)).
		Only(ctx)
	if err == nil {
		return existing, nil
	}
	if !ent.IsNotFound(err) {
		return nil, fmt.Errorf("failed to query manifestation by ISBN: %w", err)
	}

	created, err := entClient.Manifestation.Create().
		SetTitle(title).
		SetNillableSubtitle(nonEmpty(meta.Subtitle)).
		SetNillableDescription(nonEmpty(meta.Description)).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create manifestation: %w", err)
	}

	if _, err := entClient.ManifestationIdentifier.Create().
		SetManifestation(created).
		SetScheme(manifestationidentifier.SchemeIsbn).
		SetIdentifier(isbn).
		Save(ctx); err != nil {
		return nil, fmt.Errorf("failed to create manifestation ISBN: %w", err)
	}

	return created, nil
}

// Unknown values stay NULL, never "".
func nonEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func (m *Metadata) GetISBN() string {
	for _, identifier := range m.Identifiers {
		if identifier.Scheme == "isbn" {
			return identifier.Value
		}
	}
	return ""
}

func (m *Metadata) GetISSN() string {
	for _, identifier := range m.Identifiers {
		if identifier.Scheme == "issn" {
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
			Role:     strings.ToLower(collapseSpaces(c.Role)),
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
	if id.Value == "" || manifestationidentifier.SchemeValidator(manifestationidentifier.Scheme(id.Scheme)) != nil {
		return Identifier{}, false
	}
	var err error
	switch manifestationidentifier.Scheme(id.Scheme) {
	case manifestationidentifier.SchemeIsbn:
		id.Value, err = identifiers.NormalizeISBN(id.Value)
	case manifestationidentifier.SchemeIssn:
		id.Value, err = identifiers.NormalizeISSN(id.Value)
	}
	return id, err == nil
}
