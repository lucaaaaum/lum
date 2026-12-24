package documents

import (
	"context"
	"errors"
	"fmt"
	"io"
	"lum/internal/domain/catalog"
	"lum/internal/domain/identifiers"
	"slices"
	"strings"

	"github.com/sfomuseum/go-edtf"
	"github.com/sfomuseum/go-edtf/parser"
	"golang.org/x/text/language"
)

// StorageService keeps file contents under slash-separated paths relative to
// the storage root. Store never overwrites: it fails with fs.ErrExist when the
// path is taken, so callers pick another name instead of losing a file. Open
// returns a seekable reader so downloads can answer range requests (RFC 9110,
// section 14), with random access so an archive such as an EPUB is read
// without loading it whole, and fails with fs.ErrNotExist when nothing is
// stored there. Link stores what is at path under newPath as well, sharing
// the bytes when the backend can, and never overwrites either; a move is a
// Link followed by a Delete, so readers holding the old path keep finding the
// file until the move commits. Delete also removes the directories it leaves
// empty.
type StorageService interface {
	Store(ctx context.Context, path string, content io.Reader) error
	Open(ctx context.Context, path string) (StoredFile, error)
	Link(ctx context.Context, path, newPath string) error
	Delete(ctx context.Context, path string) error
}

type StoredFile interface {
	io.ReadSeekCloser
	io.ReaderAt
}

// MetadataSourceName names an external catalog in the settings that list
// which ones cataloging asks.
type MetadataSourceName string

const MetadataSourceOpenLibrary MetadataSourceName = "openlibrary"

func (MetadataSourceName) Values() []string {
	return []string{string(MetadataSourceOpenLibrary)}
}

// DescriptionSource is where the text that tells what a book is about came
// from: its own file, or an external catalog.
type DescriptionSource string

const DescriptionFromFile DescriptionSource = "file"

func (DescriptionSource) Values() []string {
	return append([]string{string(DescriptionFromFile)}, MetadataSourceName("").Values()...)
}

// MetadataSource looks a publication up in an external catalog, such as Open
// Library, to fill in what a file leaves out. It returns ErrNotFound when the
// catalog has no such publication, which no retry will change.
type MetadataSource interface {
	Lookup(ctx context.Context, query MetadataQuery) (*Metadata, error)
}

// MetadataQuery is all a lookup sends: the ISBN, or the title and author when
// there is no ISBN. Without an ISBN the source finds a Work, not an edition,
// so it answers only with Work-level data.
type MetadataQuery struct {
	ISBN   string
	Title  string
	Author string
}

var ErrNotFound = errors.New("not found in the metadata source")

type Metadata struct {
	Titles       []string
	Subtitle     string
	Contributors []Contributor
	Languages    []string
	Publisher    string
	Date         string
	Identifiers  []Identifier
	Description  string
	// DescriptionSource and WorkDescriptionSource say where each text came
	// from, so the interface can name it.
	DescriptionSource DescriptionSource
	// OriginDate is when the Work was created or first published, and
	// WorkDescription describes the Work rather than this edition. Files
	// carry neither; external sources do.
	OriginDate            string
	WorkDescription       string
	WorkDescriptionSource DescriptionSource
	// Accessibility is what the file says about how it can be read; external
	// sources say nothing of it.
	Accessibility Accessibility
}

type Contributor struct {
	Name     string
	SortName string
	Roles    []Role
	// Creator tells a Dublin Core creator, primarily responsible for the
	// resource, from a contributor, the only hint of authorship when the
	// file declares no role.
	Creator bool
}

// RelatorScheme is how EPUB 3 names the MARC Code List for Relators. Cleaned
// metadata only holds roles in it.
const RelatorScheme = "marc:relators"

type Role struct {
	Value string
	// Scheme names the vocabulary of Value as the file declares it. EPUB 2
	// roles have none, and are always MARC relators.
	Scheme string
}

type Identifier struct {
	Scheme string
	Value  string
}

type MetadataExtractor interface {
	Extract(ctx context.Context, r io.ReaderAt, size int64) (*Metadata, error)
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
		m.DescriptionSource = other.DescriptionSource
	}
	if m.OriginDate == "" {
		m.OriginDate = other.OriginDate
	}
	if m.WorkDescription == "" {
		m.WorkDescription = other.WorkDescription
		m.WorkDescriptionSource = other.WorkDescriptionSource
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
		m.Description == "" ||
		m.OriginDate == "" ||
		m.WorkDescription == ""
}

func (m *Metadata) CleanAndFormat() {
	m.Titles = cleanTitles(m.Titles)
	m.Subtitle = cleanText(m.Subtitle)
	m.Contributors = cleanContributors(m.Contributors)
	m.Languages = cleanLanguages(m.Languages)
	m.Publisher = cleanText(m.Publisher)
	m.Date = cleanDate(m.Date)
	m.Identifiers = cleanIdentifiers(m.Identifiers)
	m.Description = PlainText(m.Description)
	m.OriginDate = cleanDate(m.OriginDate)
	m.WorkDescription = PlainText(m.WorkDescription)
	m.Accessibility.Clean()
}

func cleanTitles(titles []string) []string {
	var cleaned []string
	for _, title := range titles {
		if title = cleanText(title); title != "" {
			cleaned = append(cleaned, title)
		}
	}
	return cleaned
}

// cleanText drops the placeholders programs write when they lack a value, so
// they never become a title or an agent and stay empty for external sources
// to fill.
func cleanText(s string) string {
	s = collapseSpaces(s)
	if placeholders[catalog.MatchKey(s)] {
		return ""
	}
	return s
}

func collapseSpaces(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// RDA records no creator for an anonymous work, so "Anonymous" is no name.
var placeholders = keySet(
	"Unknown", "Untitled", "Unknown author", "Unknown publisher", "Anonymous", "Anon",
	"Desconhecido", "Desconhecida", "Autor desconhecido", "Editora desconhecida", "Sem título", "Anônimo", "Anônima",
)

func keySet(values ...string) map[string]bool {
	set := map[string]bool{}
	for _, v := range values {
		set[catalog.MatchKey(v)] = true
	}
	return set
}

// Contributors are kept once per name, regardless of case, and per Dublin
// Core element, since a creator and a contributor of the same name land at
// different levels; their roles are merged.
func cleanContributors(contributors []Contributor) []Contributor {
	var cleaned []Contributor
	positions := map[string]int{}
	for _, c := range contributors {
		name := cleanText(c.Name)
		if name == "" || isSoftware(name) {
			continue
		}
		key := fmt.Sprint(catalog.MatchKey(name), c.Creator)
		roles := cleanRoles(c.Roles, c.Creator)
		if i, seen := positions[key]; seen {
			for _, role := range roles {
				if !slices.Contains(cleaned[i].Roles, role) {
					cleaned[i].Roles = append(cleaned[i].Roles, role)
				}
			}
			continue
		}
		positions[key] = len(cleaned)
		cleaned = append(cleaned, Contributor{
			Name:     name,
			SortName: cleanText(c.SortName),
			Roles:    roles,
			Creator:  c.Creator,
		})
	}
	return cleaned
}

var softwareNames = []string{"calibre", "Sigil", "Adobe InDesign", "Pandoc", "KindleGen"}

// Programs register themselves in the files they write ("calibre (7.4.0)
// [https://calibre-ebook.com]"), but a program is no LRM Agent, and it made
// the file, not the edition.
func isSoftware(name string) bool {
	key := catalog.MatchKey(name)
	for _, software := range softwareNames {
		software = catalog.MatchKey(software)
		if key == software || strings.HasPrefix(key, software+" ") {
			return true
		}
	}
	return false
}

// Only MARC relators are read, as codes or terms: a role in another scheme,
// such as ONIX, or one that is no relator, counts as undeclared. Without a
// declared role, Dublin Core's creator is the author (MARC aut) and anyone
// else an unspecified contributor (MARC ctb).
func cleanRoles(roles []Role, creator bool) []Role {
	var cleaned []Role
	for _, role := range roles {
		if role.Scheme != "" && role.Scheme != RelatorScheme {
			continue
		}
		code, ok := catalog.ParseRelator(role.Value)
		role = Role{Value: code, Scheme: RelatorScheme}
		if ok && !slices.Contains(cleaned, role) {
			cleaned = append(cleaned, role)
		}
	}
	if len(cleaned) > 0 {
		return cleaned
	}
	if creator {
		return []Role{{Value: "aut", Scheme: RelatorScheme}}
	}
	return []Role{{Value: "ctb", Scheme: RelatorScheme}}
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
