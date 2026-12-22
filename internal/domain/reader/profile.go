package reader

// Flow is how the reader moves through a book.
type Flow string

const (
	FlowPaged    Flow = "paged"
	FlowScrolled Flow = "scrolled"
)

func (Flow) Values() []string {
	return []string{string(FlowPaged), string(FlowScrolled)}
}

// WheelPaging is what turning the mouse wheel down does while the reader
// turns pages; scrolling leaves the wheel to the browser.
type WheelPaging string

const (
	WheelPagingForward  WheelPaging = "forward"
	WheelPagingBackward WheelPaging = "backward"
	WheelPagingOff      WheelPaging = "off"
)

func (WheelPaging) Values() []string {
	return []string{string(WheelPagingForward), string(WheelPagingBackward), string(WheelPagingOff)}
}

// MaxColumnCount is the most columns of text a page may show.
const MaxColumnCount = 4

// Settings are the reader settings a profile may set. A profile keeps only
// those it changes, and takes the rest from SystemDefault, so restoring a
// setting is forgetting it.
type Settings struct {
	Flow Flow
	// WheelPaging is which page turning the mouse wheel down shows.
	WheelPaging WheelPaging
	// ColumnCount is how many columns of text a page shows at most; a screen too
	// narrow for them shows fewer, since the size of the text comes first.
	ColumnCount int
	// FontSize is a percentage of the System Default's size, which is itself
	// relative to the browser's.
	FontSize int
	// LineHeight is a multiple of the font size.
	LineHeight float64
	// NotePopups shows a footnote in a popup when its reference is pointed
	// at, so the reader never leaves the page to read it.
	NotePopups bool
	// LinkPopups previews where a link to another part of the book leads.
	LinkPopups bool
	// ExternalLinkPopups shows where a link outside the book leads before it
	// is opened.
	ExternalLinkPopups bool
}

// SystemDefault is what every profile starts from, after the reading
// research in ARCHITECTURE.md: pages of two columns, as an open book,
// in the plain presentation, turned forward by the wheel, lines one and a half
// times as high as the text, with every popup on. It is fixed, so a reader can
// always return to it.
func SystemDefault() Settings {
	return Settings{
		Flow:               FlowPaged,
		WheelPaging:        WheelPagingForward,
		ColumnCount:        2,
		FontSize:           100,
		LineHeight:         1.5,
		NotePopups:         true,
		LinkPopups:         true,
		ExternalLinkPopups: true,
	}
}
