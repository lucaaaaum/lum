package documents

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode"

	"lum/internal/domain/documents"
)

// ErrNoText is returned for a unit whose text lum cannot take out of its
// format, as a PDF's page.
var ErrNoText = errors.New("lum cannot take the text out of this format yet")

// lineBreaking are the elements that start a line of their own: those the web
// reader breaks at, so a passage quoted from this text reads the same there
// and is found again.
var lineBreaking = map[string]bool{
	"br": true, "p": true, "div": true, "li": true, "dd": true, "dt": true,
	"blockquote": true, "aside": true, "section": true, "h1": true, "h2": true,
	"h3": true, "h4": true, "h5": true, "h6": true, "tr": true, "figcaption": true,
}

// UnitText is the text of a unit as a reader sees it: each run of white space
// is one space, or one line break where a new line or block starts.
func UnitText(content *documents.Content) (string, error) {
	if content.MediaType != "application/xhtml+xml" && content.MediaType != "image/svg+xml" {
		return "", ErrNoText
	}
	var text spacedText
	hidden := 0
	decoder := xml.NewDecoder(bytes.NewReader(content.Body))
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			return text.written.String(), nil
		}
		if err != nil {
			return "", fmt.Errorf("reading the unit's text: %w", err)
		}
		switch token := token.(type) {
		case xml.StartElement:
			if hidden > 0 || token.Name.Local == "head" || token.Name.Local == "style" {
				hidden++
			} else if lineBreaking[token.Name.Local] {
				text.gap = '\n'
			}
		case xml.EndElement:
			hidden = max(0, hidden-1)
		case xml.CharData:
			if hidden == 0 {
				text.write(string(token))
			}
		}
	}
}

// spacedText holds white space back until more text comes, so none is left at
// either end.
type spacedText struct {
	written strings.Builder
	gap     rune
}

func (t *spacedText) write(text string) {
	for _, character := range text {
		if unicode.IsSpace(character) {
			if t.gap == 0 {
				t.gap = ' '
			}
			continue
		}
		if t.gap != 0 && t.written.Len() > 0 {
			t.written.WriteRune(t.gap)
		}
		t.gap = 0
		t.written.WriteRune(character)
	}
}

// quoteContext is how much text around a passage is kept to tell it apart
// from others that read the same, as much as the web reader keeps.
const quoteContext = 32

var (
	// ErrQuoteNotFound is returned for a passage the unit does not hold.
	ErrQuoteNotFound = errors.New("the text does not hold this passage, word for word")
	// ErrQuoteRepeated is returned for a passage the unit holds more than
	// once, so which one is meant is unknown.
	ErrQuoteRepeated = errors.New("the text holds this passage more than once; quote more of what is around it")
)

// Quote is a passage found in a unit, after the W3C TextQuoteSelector.
type Quote struct {
	Exact, Prefix, Suffix string
	// Progression is the fraction of the unit before the passage.
	Progression float64
}

// FindQuote finds the one place of a unit's text that reads like quote,
// whatever the white space in either.
func FindQuote(unitText, quote string) (Quote, error) {
	text, exact := singleSpaced(unitText), singleSpaced(quote)
	before, after, found := strings.Cut(text, exact)
	if exact == "" || !found {
		return Quote{}, ErrQuoteNotFound
	}
	if strings.Contains(after, exact) {
		return Quote{}, ErrQuoteRepeated
	}
	ahead, behind := []rune(before), []rune(after)
	return Quote{
		Exact:       exact,
		Prefix:      string(ahead[max(0, len(ahead)-quoteContext):]),
		Suffix:      string(behind[:min(len(behind), quoteContext)]),
		Progression: float64(len(ahead)) / float64(len([]rune(text))),
	}, nil
}

func singleSpaced(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

// TotalProgression is the fraction of the whole publication before a place,
// given the fraction of its unit before it. It measures as the web reader
// does, where a unit without text counts as one character.
func TotalProgression(publication *PublicationDto, unitId string, progression float64) float64 {
	before, total := 0.0, 0.0
	for _, unit := range publication.ReadingOrder {
		length := float64(max(unit.Characters, 1))
		if unit.Id == unitId {
			before = total + progression*length
		}
		total += length
	}
	if total == 0 {
		return 0
	}
	return min(1, before/total)
}
