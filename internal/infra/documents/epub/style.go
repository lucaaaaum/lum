package epub

import (
	"strings"
)

// ResourceScheme prefixes the identifier of a resource wherever a stylesheet
// referred to its file, as in url("lum:font-1"), for the reader to replace
// with the resource it fetched.
const ResourceScheme = "lum:"

// PublisherLayer is the cascade layer (CSS Cascade 5) that holds the
// publisher's styles, so the reader's settings, declared in a later layer,
// always win without a fight over selector specificity.
const PublisherLayer = "publisher"

const maxImportDepth = 8

type styleSheet struct {
	text      string
	resources []string
}

func (b *book) styleSheetOf(it *item) (*styleSheet, error) {
	if sheet, found := b.styles[it.id]; found {
		return sheet, nil
	}
	raw, err := b.read(it)
	if err != nil {
		return nil, err
	}
	var refs idSet
	sheet := &styleSheet{text: b.rewriteStyle(it.path, string(raw), &refs)}
	sheet.resources = refs.ids
	b.styles[it.id] = sheet
	return sheet, nil
}

// rewriteStyle prepares a stylesheet for the reader. Its rules go into the
// publisher layer, which @import, @charset and @namespace may not enter: the
// imported sheets are inlined, since the reader could not fetch them by name,
// and the namespaces stay ahead of the layer, where they apply to it.
// "!important" is dropped, because an important declaration in an earlier
// layer would beat the reader's settings.
func (b *book) rewriteStyle(base, css string, refs *idSet) string {
	header, body := b.rewriteRules(base, css, refs, map[string]bool{base: true}, 0)
	return header + "@layer " + PublisherLayer + " {\n" + body + "\n}\n"
}

// rewriteDeclarations prepares a style attribute, which holds declarations
// only and cannot be put in a layer.
func (b *book) rewriteDeclarations(base, css string, refs *idSet) string {
	_, body := b.rewriteRules(base, css, refs, map[string]bool{}, maxImportDepth)
	return body
}

func (b *book) rewriteRules(base, css string, refs *idSet, visited map[string]bool, depth int) (string, string) {
	var header, body strings.Builder
	level := 0
	for i := 0; i < len(css); {
		c := css[i]
		switch {
		case strings.HasPrefix(css[i:], "/*"):
			i = commentEnd(css, i)
		case c == '"' || c == '\'':
			end := stringEnd(css, i)
			body.WriteString(css[i:end])
			i = end
		case c == '\\':
			end := min(i+2, len(css))
			body.WriteString(css[i:end])
			i = end
		case isURLToken(css, i):
			value, raw, end := urlToken(css, i)
			body.WriteString(b.styleURL(base, value, raw, refs))
			i = end
		case c == '!':
			if end, important := importantEnd(css, i); important {
				i = end
			} else {
				body.WriteByte(c)
				i++
			}
		case c == '@' && level == 0 && isStatementRule(css, i):
			end := statementEnd(css, i)
			statement := css[i:end]
			switch strings.ToLower(identAt(css, i+1)) {
			case "namespace":
				header.WriteString(strings.TrimSuffix(strings.TrimSpace(statement), ";") + ";\n")
			case "import":
				importedHeader, importedBody := b.importRule(base, statement, refs, visited, depth)
				header.WriteString(importedHeader)
				body.WriteString(importedBody)
			}
			i = end
		case c == '{':
			level++
			body.WriteByte(c)
			i++
		case c == '}':
			level = max(level-1, 0)
			body.WriteByte(c)
			i++
		default:
			body.WriteByte(c)
			i++
		}
	}
	return header.String(), body.String()
}

func commentEnd(css string, i int) int {
	if end := strings.Index(css[i+2:], "*/"); end >= 0 {
		return i + 2 + end + 2
	}
	return len(css)
}

func stringEnd(css string, i int) int {
	quote := css[i]
	for j := i + 1; j < len(css); j++ {
		switch css[j] {
		case '\\':
			j++
		case quote, '\n':
			return j + 1
		}
	}
	return len(css)
}

func isURLToken(css string, i int) bool {
	return len(css)-i >= 4 && strings.EqualFold(css[i:i+4], "url(") && (i == 0 || !isIdentByte(css[i-1]))
}

func isIdentByte(c byte) bool {
	return c == '-' || c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= 0x80
}

// urlToken reads url(...) starting at i, quoted or not, and returns the URL,
// the token as written and where it ends.
func urlToken(css string, i int) (string, string, int) {
	j := skipSpaces(css, i+4)
	var value string
	if j < len(css) && (css[j] == '"' || css[j] == '\'') {
		end := stringEnd(css, j)
		value = unescapeCSS(strings.TrimSuffix(css[j+1:end], css[j:j+1]))
		j = end
	} else {
		start := j
		for j < len(css) && css[j] != ')' {
			if css[j] == '\\' {
				j++
			}
			j++
		}
		j = min(j, len(css))
		value = unescapeCSS(strings.TrimSpace(css[start:j]))
	}
	for j < len(css) && css[j] != ')' {
		j++
	}
	end := min(j+1, len(css))
	return value, css[i:end], end
}

func skipSpaces(css string, i int) int {
	for i < len(css) && strings.IndexByte(" \t\n\r\f", css[i]) >= 0 {
		i++
	}
	return i
}

func unescapeCSS(s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			i++
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func (b *book) styleURL(base, value, raw string, refs *idSet) string {
	if value == "" || hasPrefixFold(value, "data:") || strings.HasPrefix(value, "#") {
		return raw
	}
	if it := b.resourceAt(base, value); it != nil {
		refs.add(it.id)
		return `url("` + ResourceScheme + escapeCSSString(it.id) + `")`
	}
	return `url("about:invalid")`
}

func hasPrefixFold(s, prefix string) bool {
	return len(s) >= len(prefix) && strings.EqualFold(s[:len(prefix)], prefix)
}

func escapeCSSString(s string) string {
	return strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\a `).Replace(s)
}

// importantEnd tells whether the "!" at i starts "!important", which may hold
// spaces and comments after the "!", and where it ends.
func importantEnd(css string, i int) (int, bool) {
	j := i + 1
	for {
		j = skipSpaces(css, j)
		if strings.HasPrefix(css[j:], "/*") {
			j = commentEnd(css, j)
			continue
		}
		break
	}
	if hasPrefixFold(css[j:], "important") && (j+9 == len(css) || !isIdentByte(css[j+9])) {
		return j + 9, true
	}
	return i, false
}

func isStatementRule(css string, i int) bool {
	switch strings.ToLower(identAt(css, i+1)) {
	case "charset", "import", "namespace":
		return true
	}
	return false
}

func identAt(css string, i int) string {
	end := i
	for end < len(css) && isIdentByte(css[end]) {
		end++
	}
	return css[i:end]
}

func statementEnd(css string, i int) int {
	for j := i; j < len(css); {
		switch c := css[j]; {
		case c == '"' || c == '\'':
			j = stringEnd(css, j)
		case isURLToken(css, j):
			_, _, j = urlToken(css, j)
		case c == ';':
			return j + 1
		default:
			j++
		}
	}
	return len(css)
}

// importRule inlines the sheet an @import names, inside an @media block when
// the import is conditional on a media query. Sheets already inlined, or
// imported too deep, are left out, so import cycles end.
func (b *book) importRule(base, statement string, refs *idSet, visited map[string]bool, depth int) (string, string) {
	rest := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(statement[len("@import"):]), ";"))
	var target string
	switch {
	case isURLToken(rest, 0):
		value, _, end := urlToken(rest, 0)
		target, rest = value, rest[end:]
	case rest != "" && (rest[0] == '"' || rest[0] == '\''):
		end := stringEnd(rest, 0)
		target, rest = unescapeCSS(strings.TrimSuffix(rest[1:end], rest[:1])), rest[end:]
	default:
		return "", ""
	}
	it := b.resourceAt(base, target)
	if it == nil || visited[it.path] || depth >= maxImportDepth {
		return "", ""
	}
	visited[it.path] = true
	raw, err := b.read(it)
	if err != nil {
		return "", ""
	}
	header, body := b.rewriteRules(it.path, string(raw), refs, visited, depth+1)
	media := strings.TrimSpace(rest)
	if media == "" || hasPrefixFold(media, "layer") || hasPrefixFold(media, "supports") {
		return header, body
	}
	return header, "@media " + media + " {\n" + body + "\n}\n"
}

// resourceAt finds the item a reference found in the file at base points to.
func (b *book) resourceAt(base, ref string) *item {
	target, ok := resolve(base, ref)
	if !ok || target.external {
		return nil
	}
	return b.byPath[target.path]
}

// idSet keeps identifiers in the order they were first added.
type idSet struct {
	ids  []string
	seen map[string]bool
}

func (s *idSet) add(ids ...string) {
	if s.seen == nil {
		s.seen = map[string]bool{}
	}
	for _, id := range ids {
		if !s.seen[id] {
			s.seen[id] = true
			s.ids = append(s.ids, id)
		}
	}
}
