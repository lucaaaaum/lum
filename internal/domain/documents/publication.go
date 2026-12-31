package documents

import (
	"context"
	"errors"
	"io"
)

// Publication is a Document seen as something to read rather than a file to
// download: the units a reader goes through in order, its table of contents
// and the resources the units need, after EPUB 3.3's "EPUB publication". The
// reader fetches each unit and resource on its own, so the whole file never
// reaches it, and lays reflowable units out into screen pages itself, since
// how many pages a unit fills depends on the reader's typeface, size and
// screen.
type Publication struct {
	Layout    Layout
	Direction Direction
	// Language is the publication's main language as a BCP 47 tag, which
	// the reader gives a unit that names none of its own; empty when the
	// format does not tell.
	Language string
	// Textless tells that no unit holds text, as in a scanned PDF never put
	// through OCR, so a screen reader finds nothing to read in it.
	Textless        bool
	ReadingOrder    []Unit
	TableOfContents []Heading
	Resources       []Resource
}

// charactersPerPage is about what a page of a printed novel holds.
const charactersPerPage = 1800

// Pages is how many pages the publication would have in print, so a book can
// be drawn as thick as it is: the pages themselves of a fixed layout, and an
// estimate from the text of a reflowable one, whose every unit starts a page.
func (p *Publication) Pages() int {
	pages := 0
	for i := range p.ReadingOrder {
		pages += p.PagesOf(i)
	}
	return pages
}

// PagesOf is how many of those pages the unit at an index of the reading
// order fills: one for a page of a fixed layout, and at least one for a
// reflowable unit, so the pages of a book are numbered the same on every
// screen and a place in its text always falls on the same page.
func (p *Publication) PagesOf(index int) int {
	if p.Layout == LayoutFixed {
		return 1
	}
	return max(1, (p.ReadingOrder[index].Characters+charactersPerPage-1)/charactersPerPage)
}

// Layout tells whether the units reflow to the reader's settings or keep the
// page their author laid out (EPUB's rendition:layout).
type Layout string

const (
	LayoutReflowable Layout = "reflowable"
	LayoutFixed      Layout = "fixed"
)

func (Layout) Values() []string {
	return []string{string(LayoutReflowable), string(LayoutFixed)}
}

// Direction is the order in which pages progress, which the text's language
// alone cannot tell (EPUB's page-progression-direction).
type Direction string

const (
	DirectionLeftToRight Direction = "ltr"
	DirectionRightToLeft Direction = "rtl"
	// DirectionAuto leaves the direction to the reader, which follows the
	// language of the text.
	DirectionAuto Direction = "auto"
)

func (Direction) Values() []string {
	return []string{string(DirectionLeftToRight), string(DirectionRightToLeft), string(DirectionAuto)}
}

// Unit is one part of the reading order: an EPUB spine item or a PDF page,
// and later a section of a text file. Linear is false for parts read only
// when something links to them, such as footnotes gathered in a unit of
// their own. Characters counts the text it holds, so the reader can tell how
// much of the book is left before it has loaded every unit; it is zero when
// the format cannot tell, and the reader then counts every unit alike.
// Resources lists what the unit needs, directly or through its stylesheets.
// Width and Height are the size of a fixed-layout unit's page in CSS pixels,
// zero for a reflowable one, so the reader can lay out every page of the book
// before it fetches any.
type Unit struct {
	Id         string
	MediaType  string
	Linear     bool
	Characters int
	Resources  []string
	Width      float64
	Height     float64
}

// Heading is an entry of the table of contents. It points to a unit, and to a
// place in it when Fragment is set; a Heading that only groups others points
// nowhere.
type Heading struct {
	Title    string
	UnitId   string
	Fragment string
	Children []Heading
}

// Resource is anything a unit needs to be shown: a stylesheet, a font, an
// image, a sound. Width and Height are an image's size in pixels, zero when
// unknown, so the reader can reserve its place before it arrives and the
// pages do not move when it does.
type Resource struct {
	Id        string
	MediaType string
	Width     int
	Height    int
	Loading   Loading
}

// Loading tells when the reader fetches a resource.
type Loading string

const (
	// LoadingEager resources are fetched with the unit, because the text
	// cannot be laid out without them: stylesheets and fonts.
	LoadingEager Loading = "eager"
	// LoadingLazy resources are fetched only as they come close to the screen.
	LoadingLazy Loading = "lazy"
)

func (Loading) Values() []string {
	return []string{string(LoadingEager), string(LoadingLazy)}
}

// Content is a unit or a resource ready to be sent to the reader.
type Content struct {
	MediaType string
	Body      []byte
}

// PublicationFormat reads one file format as a Publication; supporting a new
// format means writing its PublicationFormat, never a second reader. A unit
// comes out safe to show inside the instance's own pages: scripts and event
// handlers removed, references to other files replaced by the identifiers of
// the publication's units and resources, and the publisher's styles kept
// below the reader's settings. Cover answers the image the publication shows
// on its cover, read without going through its units, so a library can show
// many covers at once. Unit and Resource fail with ErrNotInPublication for an
// identifier the publication does not have, and Cover when it has no cover;
// every method fails with ErrUnreadable when the file cannot be read as its
// format.
type PublicationFormat interface {
	Publication(ctx context.Context, r io.ReaderAt, size int64) (*Publication, error)
	Unit(ctx context.Context, r io.ReaderAt, size int64, id string) (*Content, error)
	Resource(ctx context.Context, r io.ReaderAt, size int64, id string) (*Content, error)
	Cover(ctx context.Context, r io.ReaderAt, size int64) (*Content, error)
}

var (
	ErrNotInPublication = errors.New("not part of the publication")
	ErrUnreadable       = errors.New("the file cannot be read as its format")
)
