package documents

import (
	"slices"
	"testing"

	"lum/ent"
	"lum/internal/domain/documents"
)

func TestSummariesTellTheEditionBeforeTheWork(t *testing.T) {
	embodying := func(edition string, works ...string) *ent.Manifestation {
		m := &ent.Manifestation{Description: edition, DescriptionSource: documents.DescriptionFromFile}
		for _, description := range works {
			m.Edges.Expressions = append(m.Edges.Expressions, &ent.Expression{Edges: ent.ExpressionEdges{
				Work: &ent.Work{Description: description, DescriptionSource: "openlibrary"},
			}})
		}
		return m
	}
	edition := BookSummaryDto{Text: "This edition.", About: "edition", Source: "file"}
	work := BookSummaryDto{Text: "A story about Capitu.", About: "work", Source: "openlibrary"}

	tests := map[string]struct {
		m    *ent.Manifestation
		want []BookSummaryDto
	}{
		"uncataloged":           {nil, nil},
		"nothing told":          {embodying("", ""), nil},
		"both":                  {embodying("This edition.", "A story about Capitu."), []BookSummaryDto{edition, work}},
		"the work alone":        {embodying("", "A story about Capitu."), []BookSummaryDto{work}},
		"the same text told on": {embodying("This edition.", "This edition."), []BookSummaryDto{edition}},
		"markup saved before":   {embodying("<p>This edition.</p>"), []BookSummaryDto{edition}},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			if got := summariesOf(test.m); !slices.Equal(got, test.want) {
				t.Errorf("summariesOf = %+v, want %+v", got, test.want)
			}
		})
	}
}
