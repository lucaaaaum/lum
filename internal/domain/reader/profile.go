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

// Settings are the reader settings a profile may set. A profile keeps only
// those it changes, and takes the rest from SystemDefault, so restoring a
// setting is forgetting it.
type Settings struct {
	Flow Flow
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
// research in ARCHITECTURE.md: pages, in the plain presentation, with every
// popup on. It is fixed, so a reader can always return to it.
func SystemDefault() Settings {
	return Settings{
		Flow:               FlowPaged,
		NotePopups:         true,
		LinkPopups:         true,
		ExternalLinkPopups: true,
	}
}
