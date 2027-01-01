package documents

import (
	"errors"
	"strings"
	"testing"

	"lum/internal/domain/documents"
)

func xhtml(body string) *documents.Content {
	return &documents.Content{MediaType: "application/xhtml+xml", Body: []byte(body)}
}

func TestTheTextOfAUnitIsWhatAReaderSees(t *testing.T) {
	tests := []struct {
		name, body, want string
	}{
		{"blocks on lines of their own", "<html><body>\n<h1>I</h1>\n<p>Do  título.</p><p>Uma\nnoite</p></body></html>", "I\nDo título.\nUma noite"},
		{"inline elements stay in the line", "<html><body><p>Dom <em>Cas</em>murro</p></body></html>", "Dom Casmurro"},
		{"a line break", "<html><body><p>um<br/>dois</p></body></html>", "um\ndois"},
		{"neither the head nor the styles", "<html><head><title>Livro</title></head><body><style>p { color: red }</style><p>Texto</p></body></html>", "Texto"},
		{"escaped characters", "<html><body><p>Bento &amp; Capitu</p></body></html>", "Bento & Capitu"},
		{"nothing", "<html><body><img src=\"x\"/></body></html>", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := UnitText(xhtml(tt.body))
			if err != nil || got != tt.want {
				t.Errorf("UnitText = %q, %v, want %q", got, err, tt.want)
			}
		})
	}
}

func TestAUnitWithoutReadableTextIsRefused(t *testing.T) {
	if _, err := UnitText(&documents.Content{MediaType: "application/pdf"}); !errors.Is(err, ErrNoText) {
		t.Errorf("a PDF's page: %v, want ErrNoText", err)
	}
	if _, err := UnitText(xhtml("<html><body><p>")); err == nil {
		t.Error("broken markup was read")
	}
}

func TestAQuoteIsFoundWhateverItsWhiteSpace(t *testing.T) {
	before := strings.Repeat("á", 50)
	got, err := FindQuote(before+"\nolhos de\nressaca, e basta", " olhos  de ressaca")
	if err != nil {
		t.Fatal(err)
	}
	if got.Exact != "olhos de ressaca" || got.Prefix != strings.Repeat("á", 31)+" " || got.Suffix != ", e basta" {
		t.Errorf("quote = %+v", got)
	}
	if want := 51.0 / 76.0; got.Progression != want {
		t.Errorf("progression = %v, want %v", got.Progression, want)
	}
}

func TestAQuoteMustNameOnePlace(t *testing.T) {
	tests := []struct {
		quote string
		want  error
	}{
		{"Escobar", ErrQuoteNotFound},
		{"  ", ErrQuoteNotFound},
		{"Capitu", ErrQuoteRepeated},
	}
	for _, tt := range tests {
		if _, err := FindQuote("Capitu e Bento, Bento e Capitu", tt.quote); !errors.Is(err, tt.want) {
			t.Errorf("quoting %q: %v, want %v", tt.quote, err, tt.want)
		}
	}
}

func TestTheProgressionThroughTheWholeBook(t *testing.T) {
	publication := &PublicationDto{ReadingOrder: []UnitDto{{Id: "cover"}, {Id: "one", Characters: 9}, {Id: "two", Characters: 10}}}
	if got := TotalProgression(publication, "two", 0.5); got != 0.75 {
		t.Errorf("progression = %v, want 0.75", got)
	}
	if got := TotalProgression(&PublicationDto{}, "two", 0.5); got != 0 {
		t.Errorf("progression of an empty book = %v, want 0", got)
	}
}
