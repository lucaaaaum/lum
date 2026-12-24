package openlibrary

import (
	"regexp"
	"strings"
)

var (
	rule           = regexp.MustCompile(`(?m)^\s*(-{3,}|\*{3,}|_{3,})\s*$`)
	linkDefinition = regexp.MustCompile(`(?m)^\s*\[[^\]\n]+\]:\s*\S+.*$`)
	link           = regexp.MustCompile(`\[([^\[\]\n]+)\](\([^()\s]*(\([^()\s]*\)[^()\s]*)*\)|\[[^\[\]\n]*\])`)
	strong         = regexp.MustCompile(`(\*\*|__)(\S|\S[^\n]*?\S)(\*\*|__)`)
	starEmphasis   = regexp.MustCompile(`\*(\S|\S[^*\n]*?\S)\*`)
	underEmphasis  = regexp.MustCompile(`(^|[\s(“"])_(\S|\S[^_\n]*?\S)_`)
)

// plain takes the Markdown out of a description. Open Library's editors write
// in it, and by their custom what comes after a rule is a list of other
// records that hold the work, not what the book is about.
func plain(description text) string {
	about := strings.ReplaceAll(string(description), "\r\n", "\n")
	if at := rule.FindStringIndex(about); at != nil && strings.TrimSpace(about[:at[0]]) != "" {
		about = about[:at[0]]
	}
	about = linkDefinition.ReplaceAllString(about, "")
	about = link.ReplaceAllString(about, "$1")
	about = strong.ReplaceAllString(about, "$2")
	about = starEmphasis.ReplaceAllString(about, "$1")
	about = underEmphasis.ReplaceAllString(about, "$1$2")
	return strings.TrimSpace(about)
}
