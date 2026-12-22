package wikimedia

import (
	"html"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Quotes run from a line to a short paragraph; a longer one is an excerpt
// the profile cannot show whole, and a shorter one is a fragment of markup.
const (
	minQuoteLength = 12
	maxQuoteLength = 600
)

// skippedSections are the headings, in the languages lum reads, of sections
// whose quotes are not the agent's own: quotes about them, disputed or
// misattributed ones, and the lists that close an article.
var skippedSections = []string{
	"about", "disputed", "misattributed", "attributed", "quotes about", "see also", "external links", "references", "sources",
	"sobre", "atribuídas", "atribuídos", "atribuidas", "disputadas", "erroneamente", "ver também", "ligações externas", "referências", "fontes",
}

// firstQuote returns the first quote of a Wikiquote page's wikitext: the
// first top-level item of a list ("* ", while "** " holds its source) outside
// the skipped sections, cleaned of markup.
func firstQuote(wikitext string) string {
	skipping := false
	for line := range strings.SplitSeq(wikitext, "\n") {
		line = strings.TrimSpace(line)
		if heading, ok := headingOf(line); ok {
			skipping = isSkipped(heading)
			continue
		}
		if skipping || !strings.HasPrefix(line, "*") || strings.HasPrefix(line, "**") {
			continue
		}
		text := cleanWikitext(strings.TrimPrefix(line, "*"))
		length := utf8.RuneCountInString(text)
		if length >= minQuoteLength && length <= maxQuoteLength {
			return text
		}
	}
	return ""
}

func headingOf(line string) (string, bool) {
	if len(line) < 4 || !strings.HasPrefix(line, "==") || !strings.HasSuffix(line, "==") {
		return "", false
	}
	return strings.ToLower(strings.TrimSpace(strings.Trim(line, "="))), true
}

func isSkipped(heading string) bool {
	for _, skipped := range skippedSections {
		if strings.Contains(heading, skipped) {
			return true
		}
	}
	return false
}

var (
	references   = regexp.MustCompile(`(?is)<ref[^>/]*/>|<ref[^>]*>.*?</ref>`)
	tags         = regexp.MustCompile(`<[^>]+>`)
	pipedLinks   = regexp.MustCompile(`\[\[[^\]|]*\|([^\]]*)\]\]`)
	plainLinks   = regexp.MustCompile(`\[\[([^\]]*)\]\]`)
	externalText = regexp.MustCompile(`\[(?:https?:)?//[^\s\]]+\s+([^\]]*)\]`)
	external     = regexp.MustCompile(`\[(?:https?:)?//[^\]]*\]`)
	emphasis     = regexp.MustCompile(`'{2,}`)
	spaces       = regexp.MustCompile(`\s+`)
)

// cleanWikitext turns a line of wikitext into plain text: templates,
// references and tags go, links keep their text.
func cleanWikitext(text string) string {
	text = withoutTemplates(text)
	text = references.ReplaceAllString(text, "")
	text = tags.ReplaceAllString(text, "")
	text = pipedLinks.ReplaceAllString(text, "$1")
	text = plainLinks.ReplaceAllString(text, "$1")
	text = externalText.ReplaceAllString(text, "$1")
	text = external.ReplaceAllString(text, "")
	text = emphasis.ReplaceAllString(text, "")
	text = html.UnescapeString(text)
	return strings.TrimSpace(spaces.ReplaceAllString(text, " "))
}

// withoutTemplates drops {{templates}}, which nest, so no expression can.
func withoutTemplates(text string) string {
	var kept strings.Builder
	depth := 0
	for i := 0; i < len(text); i++ {
		switch {
		case strings.HasPrefix(text[i:], "{{"):
			depth++
			i++
		case depth > 0 && strings.HasPrefix(text[i:], "}}"):
			depth--
			i++
		case depth == 0:
			kept.WriteByte(text[i])
		}
	}
	return kept.String()
}

// plainText turns the HTML Commons gives for a file's author into text.
func plainText(markup string) string {
	text := tags.ReplaceAllString(markup, " ")
	text = html.UnescapeString(text)
	return strings.TrimSpace(spaces.ReplaceAllString(text, " "))
}

// truncate cuts text at the last sentence that fits in limit characters.
func truncate(text string, limit int) string {
	if utf8.RuneCountInString(text) <= limit {
		return text
	}
	cut := string([]rune(text)[:limit])
	if end := strings.LastIndexAny(cut, ".!?"); end > 0 {
		return cut[:end+1]
	}
	return strings.TrimSpace(cut) + "…"
}
