package catalog

import (
	"strings"
	"unicode"

	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
)

var folder = cases.Fold()

// MatchKey reduces a name or title to the form two spellings of the same one
// share, so that "Machado de Assis", "MACHADO DE ASSIS" and "Machado  de
// Assís" compare equal. It folds case and diacritics, and treats punctuation
// as a space, since files write "J.R.R." as well as "J. R. R.".
func MatchKey(s string) string {
	var b strings.Builder
	for _, r := range norm.NFD.String(folder.String(s)) {
		switch {
		case unicode.Is(unicode.Mn, r):
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
		default:
			b.WriteRune(' ')
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}
