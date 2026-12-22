// Package annotations holds what the domain knows of the annotations users
// make on Documents.
package annotations

// Motivation says why an annotation was made, after the W3C Web Annotation
// Vocabulary.
type Motivation string

const (
	// Highlighting marks a passage, with or without a note about it.
	Highlighting Motivation = "highlighting"
	// Bookmarking marks a place to come back to.
	Bookmarking Motivation = "bookmarking"
)

func (Motivation) Values() []string {
	return []string{
		string(Highlighting),
		string(Bookmarking),
	}
}
