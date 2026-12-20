package documents

// ReaderFetch is how many pages the reader fetches beyond the one shown,
// forward and back, a page being a screen's height when scrolling.
type ReaderFetch struct {
	Ahead  int
	Behind int
}

// MaxReaderFetchPages bounds each direction, since a reader that fetches more
// than this many screens ahead is fetching the whole book.
const MaxReaderFetchPages = 100

// DefaultReaderFetch fetches further forward than back, because readers move
// forward far more often than they turn back.
func DefaultReaderFetch() ReaderFetch {
	return ReaderFetch{Ahead: 10, Behind: 5}
}

// Within is what a user who chose ahead and behind fetches under the instance
// limit: the smaller of the two in each direction, and the limit itself where
// they chose nothing. The choice is never rewritten, so lowering the limit
// does not take it away, and raising the limit again gives it back.
func (limit ReaderFetch) Within(ahead, behind *int) ReaderFetch {
	return ReaderFetch{
		Ahead:  smallerOf(limit.Ahead, ahead),
		Behind: smallerOf(limit.Behind, behind),
	}
}

func smallerOf(limit int, chosen *int) int {
	if chosen == nil {
		return limit
	}
	return min(limit, *chosen)
}

// IsValidReaderFetchPages tells whether pages is a count of pages the reader
// may fetch in one direction.
func IsValidReaderFetchPages(pages int) bool {
	return pages >= 0 && pages <= MaxReaderFetchPages
}
