package documents

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// LibrarySettings are the instance's choices of where stored files go.
type LibrarySettings struct {
	Layout   LibraryLayout
	Template PathTemplate
}

// LibraryLayout says whether stored files follow the catalog. Under organized
// and fixed, a cataloged file lives where the PathTemplate places it, so the
// storage directory reads as a library without lum; an uncataloged one waits
// under UncatalogedDir.
type LibraryLayout string

const (
	// LibraryOrganized moves a file whenever its catalog record, or the
	// template, changes where it belongs.
	LibraryOrganized LibraryLayout = "organized"
	// LibraryFixed places a file once, when it is first cataloged, and never
	// moves it again, for those who rearrange the directory by hand.
	LibraryFixed LibraryLayout = "fixed"
	// LibraryFlat keeps every file under UncatalogedDir.
	LibraryFlat LibraryLayout = "flat"
)

func (LibraryLayout) Values() []string {
	return []string{
		string(LibraryOrganized),
		string(LibraryFixed),
		string(LibraryFlat),
	}
}

// UncatalogedDir holds the files the layout has not placed.
const UncatalogedDir = "uncataloged"

// PathTemplate is where the layout places a cataloged edition: directories
// and a file name, separated by "/", mixing text with fields in braces. The
// extension, and a number for a second file of the same place, are added
// after it. Text around a field the edition lacks goes with it, so
// "{title} ({language}, {publisher}, {year})" gives "Dom Casmurro (pt, 1899)"
// without a publisher, and "Dom Casmurro" without any of the three.
type PathTemplate struct {
	source   string
	segments [][]templateToken
}

// A token is either text or a field.
type templateToken struct {
	text  string
	field string
}

const defaultPathTemplate = "{author}/{work}/{title}. {part} ({language}, {publisher}, {year})"

// PathFields are the fields a PathTemplate may use, as PathValues fills them.
var PathFields = []string{"author", "authors", "work", "title", "subtitle", "part", "language", "publisher", "year", "isbn", "translator"}

// DefaultPathTemplate files an edition under its first author and its Work:
// "Machado de Assis/Dom Casmurro/Dom Casmurro (pt, Garnier, 1899)".
func DefaultPathTemplate() PathTemplate {
	template, err := ParsePathTemplate(defaultPathTemplate)
	if err != nil {
		panic(err)
	}
	return template
}

// ParsePathTemplate rejects a template that could not place a file: an
// unknown field, a brace left open, an empty directory, "." or "..", a file
// name without any field, which would give every edition the same name, and
// a first directory that is UncatalogedDir.
func ParsePathTemplate(source string) (PathTemplate, error) {
	if strings.TrimSpace(source) == "" {
		return PathTemplate{}, errors.New("the path template is empty")
	}
	template := PathTemplate{source: source}
	for segment := range strings.SplitSeq(source, "/") {
		switch strings.TrimSpace(segment) {
		case "":
			return PathTemplate{}, fmt.Errorf("the path template %q has an empty directory", source)
		case ".", "..":
			return PathTemplate{}, fmt.Errorf("the path template %q uses %q as a directory", source, segment)
		}
		tokens, err := parseSegment(segment)
		if err != nil {
			return PathTemplate{}, fmt.Errorf("the path template %q: %w", source, err)
		}
		template.segments = append(template.segments, tokens)
	}
	if !slices.ContainsFunc(template.segments[len(template.segments)-1], isField) {
		return PathTemplate{}, fmt.Errorf("the file name of the path template %q has no field", source)
	}
	if first := template.segments[0]; len(template.segments) > 1 && len(first) == 1 && first[0].text == UncatalogedDir {
		return PathTemplate{}, fmt.Errorf("the path template %q places files under %s/, which holds the uncataloged ones", source, UncatalogedDir)
	}
	return template, nil
}

func parseSegment(segment string) ([]templateToken, error) {
	var tokens []templateToken
	for segment != "" {
		open := strings.IndexAny(segment, "{}")
		if open < 0 {
			return append(tokens, templateToken{text: segment}), nil
		}
		if segment[open] == '}' {
			return nil, fmt.Errorf("a %q closes no field", "}")
		}
		if open > 0 {
			tokens = append(tokens, templateToken{text: segment[:open]})
		}
		length := strings.IndexAny(segment[open+1:], "{}")
		if length < 0 || segment[open+1+length] == '{' {
			return nil, fmt.Errorf("the field at %q is not closed", segment[open:])
		}
		field := segment[open+1 : open+1+length]
		if !slices.Contains(PathFields, field) {
			return nil, fmt.Errorf("unknown field {%s}; the fields are %s", field, strings.Join(PathFields, ", "))
		}
		tokens = append(tokens, templateToken{field: field})
		segment = segment[open+2+length:]
	}
	return tokens, nil
}

func isField(token templateToken) bool {
	return token.field != ""
}

func (t PathTemplate) String() string {
	return t.source
}

// PathValues are an edition's values for the fields of a PathTemplate, empty
// when unknown.
type PathValues struct {
	// Author is the first author, or whoever stands for one, such as an
	// anthology's compiler.
	Author string
	// Authors are every author, joined by " & ".
	Authors    string
	Work       string
	Title      string
	Subtitle   string
	Part       string
	Language   string
	Publisher  string
	Year       string
	ISBN       string
	Translator string
}

func (v PathValues) value(field string) string {
	switch field {
	case "author":
		return v.Author
	case "authors":
		return v.Authors
	case "work":
		return v.Work
	case "title":
		return v.Title
	case "subtitle":
		return v.Subtitle
	case "part":
		return v.Part
	case "language":
		return v.Language
	case "publisher":
		return v.Publisher
	case "year":
		return v.Year
	case "isbn":
		return v.ISBN
	case "translator":
		return v.Translator
	}
	return ""
}

// Render fills the template in, one string per directory and the file name
// last. A value never adds a directory: its slashes become "_". A segment can
// come out empty when every field in it is.
func (t PathTemplate) Render(values PathValues) []string {
	rendered := make([]string, len(t.segments))
	for i, tokens := range t.segments {
		rendered[i] = renderSegment(tokens, values)
	}
	return rendered
}

// separators are what text around a field may be made of and still go with
// it when the field is empty.
const separators = " ,;:-–—._|&+·"

// edgeSeparators are trimmed from a rendered segment's edges; dots and dashes
// stay, since they may belong to a value ("-0350", "A.I.").
const edgeSeparators = " ,;:|&+·"

var emptyBrackets = regexp.MustCompile(`\(\s*\)|\[\s*\]`)

// renderSegment drops, for each empty field, the separators that tie it to
// what comes before it, or to what follows when nothing but an opening
// bracket comes before: "(, 1899)" never appears.
func renderSegment(tokens []templateToken, values PathValues) string {
	parts := make([]string, len(tokens))
	for i, token := range tokens {
		parts[i] = token.text
		if isField(token) {
			parts[i] = strings.NewReplacer("/", "_", `\`, "_").Replace(values.value(token.field))
		}
	}
	for i, token := range tokens {
		if !isField(token) || parts[i] != "" {
			continue
		}
		before := strings.TrimRight(strings.Join(parts[:i], ""), separators)
		previousIsSeparated := i > 0 && !isField(tokens[i-1]) && strings.TrimRight(parts[i-1], separators) != parts[i-1]
		if previousIsSeparated && before != "" && !strings.HasSuffix(before, "(") && !strings.HasSuffix(before, "[") {
			parts[i-1] = strings.TrimRight(parts[i-1], separators)
		} else if i+1 < len(tokens) && !isField(tokens[i+1]) {
			parts[i+1] = strings.TrimLeft(parts[i+1], separators)
		}
	}
	segment := emptyBrackets.ReplaceAllString(strings.Join(parts, ""), "")
	return strings.Trim(strings.Join(strings.Fields(segment), " "), edgeSeparators)
}
