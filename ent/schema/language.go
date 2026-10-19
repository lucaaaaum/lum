package schema

import (
	"fmt"

	"golang.org/x/text/language"
)

// languageTagMaxLen is the minimum length BCP 47 (RFC 5646, section 4.4.1)
// asks implementations to support for a language tag.
const languageTagMaxLen = 35

// validateLanguageTag accepts only well-formed BCP 47 tags in canonical form
// (e.g. "pt-BR", not "pt_br" or "PT-br"). Callers are expected to canonicalize
// input before storing it. Use "und" when the language is undetermined.
func validateLanguageTag(s string) error {
	tag, err := language.Parse(s)
	if err != nil {
		return fmt.Errorf("invalid BCP 47 language tag %q: %w", s, err)
	}
	if canonical := tag.String(); canonical != s {
		return fmt.Errorf("language tag %q is not in canonical form, use %q", s, canonical)
	}
	return nil
}
