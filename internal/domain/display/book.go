package display

// BookView is the angle the books on a shelf are seen from. The shelf turns
// with them, so both are always seen from the same place (DESIGN.md R125).
type BookView string

const (
	// BookViewFront shows the cover alone, straight on.
	BookViewFront BookView = "front"
	// BookViewAbove looks down on the book, showing the top of its pages.
	BookViewAbove BookView = "above"
	// BookViewAboveTurned looks down on a book turned a little, showing the
	// top and the fore edge of its pages.
	BookViewAboveTurned BookView = "above_turned"
	// BookViewSide shows the fore edge of the pages with the cover's lines
	// kept level.
	BookViewSide BookView = "side"
	// BookViewSidePerspective is BookViewSide with the perspective of a book
	// close to the eye.
	BookViewSidePerspective BookView = "side_perspective"
)

func (BookView) Values() []string {
	return []string{string(BookViewFront), string(BookViewAbove), string(BookViewAboveTurned), string(BookViewSide), string(BookViewSidePerspective)}
}
