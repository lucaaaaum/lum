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

// Typeface is what the text of a reflowable book is set in.
type Typeface string

const (
	TypefaceSerif     Typeface = "serif"
	TypefaceSansSerif Typeface = "sans_serif"
	TypefaceLiterata  Typeface = "literata"
	// TypefaceAtkinsonHyperlegible is the Braille Institute's, for low vision.
	TypefaceAtkinsonHyperlegible Typeface = "atkinson_hyperlegible"
	// TypefaceOpenDyslexic is offered because some readers prefer it, though
	// spacing helps dyslexic readers more.
	TypefaceOpenDyslexic Typeface = "open_dyslexic"
	// TypefacePublisher leaves the text in what the book chose.
	TypefacePublisher Typeface = "publisher"
)

func (Typeface) Values() []string {
	return []string{
		string(TypefaceSerif), string(TypefaceSansSerif), string(TypefaceLiterata),
		string(TypefaceAtkinsonHyperlegible), string(TypefaceOpenDyslexic), string(TypefacePublisher),
	}
}

// TextAlign is how lines are aligned, after the CSS property.
type TextAlign string

const (
	TextAlignStart TextAlign = "start"
	// TextAlignJustify always hyphenates, since justified lines without it
	// leave uneven gaps between words.
	TextAlignJustify TextAlign = "justify"
)

func (TextAlign) Values() []string {
	return []string{string(TextAlignStart), string(TextAlignJustify)}
}

// Palette is the pair of colors of the text and the page.
type Palette string

const (
	PalettePaper Palette = "paper"
	PaletteWhite Palette = "white"
	PaletteSepia Palette = "sepia"
	PaletteNight Palette = "night"
	// PaletteCustom takes the colors the user chose.
	PaletteCustom Palette = "custom"
)

func (Palette) Values() []string {
	return []string{
		string(PalettePaper), string(PaletteWhite), string(PaletteSepia), string(PaletteNight), string(PaletteCustom),
	}
}

// MaxColumnCount is the most columns of text, or pages of a fixed layout, that
// may show at once.
const MaxColumnCount = 4

// Settings are the reader settings a profile may set. A profile keeps only
// those it changes, and takes the rest from SystemDefault, so restoring a
// setting is forgetting it.
type Settings struct {
	Flow Flow
	// WheelPaging is which page turning the mouse wheel down shows.
	WheelPaging WheelPaging
	// ColumnCount is how many columns of text, or pages of a fixed layout, show at
	// once at most; a screen too small for them shows fewer, since the size of the
	// text comes first.
	ColumnCount int
	// FontSize is a percentage of the System Default's size, which is itself
	// relative to the browser's.
	FontSize int
	// LineHeight is a multiple of the font size.
	LineHeight float64
	Typeface   Typeface
	// LineLength is the longest line of a column, in characters.
	LineLength int
	// LetterSpacing, WordSpacing and ParagraphSpacing are multiples of the
	// font size; 0 leaves what the book chose.
	LetterSpacing    float64
	WordSpacing      float64
	ParagraphSpacing float64
	// MarginInline is the space on each side of a column, and MarginBlock the
	// one above and below the text, in CSS pixels.
	MarginInline int
	MarginBlock  int
	TextAlign    TextAlign
	// Hyphenation hyphenates lines aligned at their start.
	Hyphenation bool
	Palette     Palette
	// TextColor and BackgroundColor are what PaletteCustom takes, in CSS
	// hexadecimal notation.
	TextColor       string
	BackgroundColor string
	// NotePopups shows a footnote in a popup when its reference is pointed
	// at, so the reader never leaves the page to read it.
	NotePopups bool
	// LinkPopups previews where a link to another part of the book leads.
	LinkPopups bool
	// ExternalLinkPopups shows where a link outside the book leads before it
	// is opened.
	ExternalLinkPopups bool
	// AnnouncePages tells a screen reader each page turned to, and where in
	// the chapter it is, as a printed book's page number would show.
	AnnouncePages bool
	// HideInterface opens the reader with only the book on screen, for
	// readers who want nothing but the page, as on a printed book.
	HideInterface bool
}

// SystemDefault is what every profile starts from, after the reading
// research in ARCHITECTURE.md: pages of two columns, as an open book,
// in the plain presentation, turned forward by the wheel, lines one and a half
// times as high as the text and of at most 60 characters, aligned at their
// start, dark on a slightly warm background, with every popup and the announcement of pages on, and the interface shown. It is fixed,
// so a reader can always return to it.
func SystemDefault() Settings {
	return Settings{
		Flow:               FlowPaged,
		WheelPaging:        WheelPagingForward,
		ColumnCount:        2,
		FontSize:           100,
		LineHeight:         1.5,
		Typeface:           TypefaceSerif,
		LineLength:         60,
		MarginInline:       24,
		MarginBlock:        32,
		TextAlign:          TextAlignStart,
		Palette:            PalettePaper,
		TextColor:          "#221e19",
		BackgroundColor:    "#f8f2e6",
		NotePopups:         true,
		LinkPopups:         true,
		ExternalLinkPopups: true,
		AnnouncePages:      true,
	}
}
