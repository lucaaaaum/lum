package documents

import (
	"html"
	"regexp"
	"strings"
)

var (
	lineBreaks = regexp.MustCompile(`(?i)<br\s*/?>`)
	blockEnds  = regexp.MustCompile(`(?i)</(p|div|h[1-6]|li|ul|ol|blockquote)\s*>`)
	tags       = regexp.MustCompile(`</?[a-zA-Z][^<>]*(>|$)|<!--.*?-->`)
	blankLines = regexp.MustCompile(`\s*\n\s*\n\s*`)
)

// PlainText takes the markup out of a description, keeping its paragraphs.
// Dublin Core asks for text, but calibre and many publishers write HTML in
// dc:description.
func PlainText(description string) string {
	text := lineBreaks.ReplaceAllString(description, "\n")
	text = blockEnds.ReplaceAllString(text, "\n\n")
	text = tags.ReplaceAllString(text, "")
	text = strings.ReplaceAll(html.UnescapeString(text), "\u00a0", " ")
	return strings.TrimSpace(blankLines.ReplaceAllString(text, "\n\n"))
}
