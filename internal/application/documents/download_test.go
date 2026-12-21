package documents

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"lum/ent"
	"lum/internal/domain/catalog"
)

func cataloged(title string, authors ...string) *ent.Manifestation {
	var contributions []*ent.WorkContribution
	for _, name := range authors {
		contributions = append(contributions, &ent.WorkContribution{
			Role:  catalog.WorkRoleAuthor,
			Edges: ent.WorkContributionEdges{Agent: &ent.Agent{ID: uuid.New(), Name: name}},
		})
	}
	work := &ent.Work{Edges: ent.WorkEdges{Contributions: contributions}}
	return &ent.Manifestation{
		Title: title,
		Edges: ent.ManifestationEdges{Expressions: []*ent.Expression{{Edges: ent.ExpressionEdges{Work: work}}}},
	}
}

func TestDownloadName(t *testing.T) {
	id := uuid.MustParse("01938f2e-0000-7000-8000-000000000000")
	tests := []struct {
		name             string
		manifestation    *ent.Manifestation
		originalFilename string
		want             string
	}{
		{"title and author", cataloged("Dom Casmurro", "Machado de Assis"), "dc.pdf", "Dom Casmurro - Machado de Assis.epub"},
		{"several authors", cataloged("Good Omens", "Terry Pratchett", "Neil Gaiman"), "", "Good Omens - Terry Pratchett & Neil Gaiman.epub"},
		{"no author", cataloged("Contos Fluminenses"), "", "Contos Fluminenses.epub"},
		{"reserved characters", cataloged("Quem? / Onde: \"aqui\"", "Ada Lovelace"), "", "Quem_ _ Onde_ _aqui_ - Ada Lovelace.epub"},
		{"uncataloged", nil, "memórias póstumas.pdf", "memórias póstumas.epub"},
		{"trailing dots", nil, "notas....pdf", "notas.epub"},
		{"nothing to name it", nil, "", id.String() + ".epub"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := &ent.Document{
				ID:               id,
				OriginalFilename: tt.originalFilename,
				Edges: ent.DocumentEdges{
					File:          &ent.File{Path: "uncataloged/x.epub"},
					Manifestation: tt.manifestation,
				},
			}
			if got := DownloadName(d); got != tt.want {
				t.Errorf("DownloadName = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDownloadNameFitsTheFileSystem(t *testing.T) {
	d := &ent.Document{
		ID: uuid.New(),
		Edges: ent.DocumentEdges{
			File:          &ent.File{Path: "uncataloged/x.epub"},
			Manifestation: cataloged(strings.Repeat("ã", 200), "Machado de Assis"),
		},
	}
	got := DownloadName(d)
	if len(got) > maxFileNameBytes || !strings.HasSuffix(got, "ã.epub") {
		t.Errorf("DownloadName = %q (%d bytes), want at most %d bytes, cut on a character, with the extension", got, len(got), maxFileNameBytes)
	}
}
