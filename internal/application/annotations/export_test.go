package annotations

import (
	"testing"

	"lum/internal/domain/documents"
)

func TestAPassageFallsUnderTheLastHeadingBeforeIt(t *testing.T) {
	outline := OutlineOf(&documents.Publication{
		ReadingOrder: []documents.Unit{{Id: "cover"}, {Id: "c1"}, {Id: "c2"}, {Id: "c3"}},
		TableOfContents: []documents.Heading{
			{Title: " Parte I ", UnitId: "c1", Children: []documents.Heading{{Title: "Capítulo II", UnitId: "c2"}}},
			{Title: "", UnitId: "c3"},
		},
	})
	for unit, want := range map[string]string{"cover": "", "c1": "Parte I", "c2": "Capítulo II", "c3": "Capítulo II", "missing": ""} {
		if got := outline.Heading(unit); got != want {
			t.Errorf("Heading(%q) = %q, want %q", unit, got, want)
		}
	}
}

func TestMarkdownOfAPassageShowsItsCharactersAsWritten(t *testing.T) {
	if got := inlineMarkdown(" *Capitu* [olhos] #1 <b> "); got != `\*Capitu\* \[olhos\] \#1 \<b\>` {
		t.Errorf("inlineMarkdown = %q", got)
	}
}
