package identifiers

import "slices"

// Scheme is the system an identifier belongs to: standard schemes first, then
// provider-specific ones.
type Scheme string

const (
	SchemeISBN        Scheme = "isbn"         // ISO 2108; stored as ISBN-13 digits, ISBN-10 is converted
	SchemeISSN        Scheme = "issn"         // ISO 3297; stored as NNNN-NNNC
	SchemeDOI         Scheme = "doi"          // ISO 26324
	SchemeLCCN        Scheme = "lccn"         // Library of Congress Control Number
	SchemeOCLC        Scheme = "oclc"         // OCLC / WorldCat number
	SchemeASIN        Scheme = "asin"         // Amazon Standard Identification Number
	SchemeGoogleBooks Scheme = "google_books" // Google Books volume ID
	SchemeOpenLibrary Scheme = "open_library" // Open Library edition ID (OL…M)
	SchemeGoodreads   Scheme = "goodreads"    // Goodreads book ID
)

var schemes = []Scheme{
	SchemeISBN,
	SchemeISSN,
	SchemeDOI,
	SchemeLCCN,
	SchemeOCLC,
	SchemeASIN,
	SchemeGoogleBooks,
	SchemeOpenLibrary,
	SchemeGoodreads,
}

func (Scheme) Values() []string {
	values := make([]string, len(schemes))
	for i, scheme := range schemes {
		values[i] = string(scheme)
	}
	return values
}

func (s Scheme) IsValid() bool {
	return slices.Contains(schemes, s)
}

// Normalize validates value under the scheme's standard and returns the form
// it is stored and queried in, so the same identifier typed differently
// compares equal. Schemes without a standard form are returned unchanged.
func (s Scheme) Normalize(value string) (string, error) {
	switch s {
	case SchemeISBN:
		return NormalizeISBN(value)
	case SchemeISSN:
		return NormalizeISSN(value)
	default:
		return value, nil
	}
}
