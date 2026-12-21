package documents

import "errors"

// ReaderFetch is how many pages the reader fetches beyond the one shown,
// forward and back, a page being a screen's height when scrolling.
type ReaderFetch struct {
	Ahead  int
	Behind int
}

// DefaultReaderFetch fetches further forward than back, because readers move
// forward far more often than they turn back.
func DefaultReaderFetch() ReaderFetch {
	return ReaderFetch{Ahead: 10, Behind: 5}
}

// Within is what a user who chose ahead and behind fetches under the instance
// limit: the smaller of the two in each direction, and the limit itself where
// they chose nothing. A choice saved under a higher limit is never rewritten,
// so lowering the limit does not take it away, and raising the limit again
// gives it back.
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

// ErrAboveReaderFetchLimit is returned for a choice of how far the reader
// fetches that the instance does not allow.
var ErrAboveReaderFetchLimit = errors.New("the reader may not fetch that many pages on this instance")

// Allows tells whether a user may choose ahead and behind, nil being no
// change: never more than the limit, since a reader asked for more would not
// get it.
func (limit ReaderFetch) Allows(ahead, behind *int) bool {
	return (ahead == nil || *ahead <= limit.Ahead) && (behind == nil || *behind <= limit.Behind)
}

// IsValidReaderFetchPages tells whether pages is a count of pages the reader
// may fetch in one direction. There is no upper bound: the instance's owner
// decides how much their server and their readers' connections can take.
func IsValidReaderFetchPages(pages int) bool {
	return pages >= 0
}
